package fleet

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// DefaultMaxPreviewBytes caps workspace file previews at 128 KiB.
const DefaultMaxPreviewBytes = 128 * 1024

// ErrPathOutsideWorkspace is returned when a requested path escapes the workspace root.
var ErrPathOutsideWorkspace = errors.New("path escapes workspace root")

// FileEntry describes a file or directory in the workspace tree.
type FileEntry struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size"`
}

// FilePreview holds a safely bounded workspace file preview.
type FilePreview struct {
	Path      string `json:"path"`
	Content   string `json:"content"`
	Size      int64  `json:"size"`
	Truncated bool   `json:"truncated"`
	Binary    bool   `json:"binary"`
}

// DiffResult holds the workspace git diff output.
type DiffResult struct {
	CWD        string `json:"cwd"`
	Diff       string `json:"diff"`
	HasChanges bool   `json:"hasChanges"`
	Error      string `json:"error,omitempty"`
}

var skippedDirs = map[string]bool{
	".git":         true,
	".devcache":    true,
	".claude":      true,
	".omp":         true,
	".cache":       true,
	"node_modules": true,
	"vendor":       true,
	"dist":         true,
	"build":        true,
	"target":       true,
	".next":        true,
	"__pycache__":  true,
	".venv":        true,
}

// ListFiles walks root safely and returns up to maxEntries workspace entries.
func ListFiles(root string, maxEntries int) ([]FileEntry, error) {
	if maxEntries <= 0 {
		maxEntries = 400
	}
	absRoot, err := resolveRoot(root)
	if err != nil {
		return nil, err
	}

	var entries []FileEntry
	err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if path == absRoot {
			return nil
		}
		name := d.Name()
		if d.IsDir() && skippedDirs[name] {
			return filepath.SkipDir
		}
		rel, rerr := filepath.Rel(absRoot, path)
		if rerr != nil {
			return nil
		}
		var size int64
		if !d.IsDir() {
			if info, ierr := d.Info(); ierr == nil {
				size = info.Size()
			}
		}
		entries = append(entries, FileEntry{
			Path:  filepath.ToSlash(rel),
			Name:  name,
			IsDir: d.IsDir(),
			Size:  size,
		})
		if len(entries) >= maxEntries {
			return fs.SkipAll
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.SkipAll) {
		return nil, err
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return entries[i].Path < entries[j].Path
	})
	return entries, nil
}

// ReadFilePreview reads a workspace file safely contained under root, capped at maxBytes (default 128 KiB).
func ReadFilePreview(root, relPath string, maxBytes int64) (FilePreview, error) {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxPreviewBytes
	}
	target, cleanRel, err := SafeContainPath(root, relPath)
	if err != nil {
		return FilePreview{}, err
	}

	info, err := os.Stat(target)
	if err != nil {
		return FilePreview{}, err
	}
	if info.IsDir() {
		return FilePreview{}, errors.New("path is a directory")
	}

	f, err := os.Open(target)
	if err != nil {
		return FilePreview{}, err
	}
	defer f.Close()

	buf, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return FilePreview{}, err
	}

	truncated := int64(len(buf)) > maxBytes
	if truncated {
		buf = buf[:maxBytes]
	}

	sampleLen := len(buf)
	if sampleLen > 512 {
		sampleLen = 512
	}
	if bytes.IndexByte(buf[:sampleLen], 0) >= 0 {
		return FilePreview{
			Path:      cleanRel,
			Size:      info.Size(),
			Truncated: truncated,
			Binary:    true,
		}, nil
	}

	return FilePreview{
		Path:      cleanRel,
		Content:   string(buf),
		Size:      info.Size(),
		Truncated: truncated,
		Binary:    false,
	}, nil
}

// SafeContainPath resolves relPath inside root and rejects directory traversal or symlink escapes.
func SafeContainPath(root, relPath string) (string, string, error) {
	if strings.TrimSpace(relPath) == "" {
		return "", "", ErrPathOutsideWorkspace
	}
	absRoot, err := resolveRoot(root)
	if err != nil {
		return "", "", err
	}
	if filepath.IsAbs(relPath) {
		return "", "", ErrPathOutsideWorkspace
	}
	cleaned := filepath.Clean(relPath)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) {
		return "", "", ErrPathOutsideWorkspace
	}

	joined := filepath.Join(absRoot, cleaned)
	relCheck, err := filepath.Rel(absRoot, joined)
	if err != nil || relCheck == ".." || strings.HasPrefix(relCheck, ".."+string(filepath.Separator)) {
		return "", "", ErrPathOutsideWorkspace
	}

	resolved, err := filepath.EvalSymlinks(joined)
	if err != nil {
		// If file does not exist yet, return os.ErrNotExist via caller or check parent.
		if os.IsNotExist(err) {
			return "", "", err
		}
		return "", "", ErrPathOutsideWorkspace
	}
	relResolved, err := filepath.Rel(absRoot, resolved)
	if err != nil || relResolved == ".." || strings.HasPrefix(relResolved, ".."+string(filepath.Separator)) {
		return "", "", ErrPathOutsideWorkspace
	}
	return resolved, filepath.ToSlash(relResolved), nil
}

// GitDiff runs read-only git diff using --no-optional-locks in root.
func GitDiff(ctx context.Context, root string) DiffResult {
	absRoot, err := resolveRoot(root)
	if err != nil {
		return DiffResult{CWD: root, Error: err.Error()}
	}

	out, err := runGitDiffCmd(ctx, absRoot, "--no-optional-locks", "diff", "HEAD")
	if err != nil {
		// Fallback for repos without an initial commit.
		fallback, ferr := runGitDiffCmd(ctx, absRoot, "--no-optional-locks", "diff")
		if ferr != nil {
			return DiffResult{CWD: absRoot, Error: strings.TrimSpace(err.Error())}
		}
		out = fallback
	}

	const maxDiffBytes = 256 * 1024
	if len(out) > maxDiffBytes {
		out = out[:maxDiffBytes] + "\n... (diff truncated at 256 KiB)\n"
	}
	trimmed := strings.TrimSpace(out)
	return DiffResult{
		CWD:        absRoot,
		Diff:       out,
		HasChanges: trimmed != "",
	}
}

func runGitDiffCmd(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", errors.New(msg)
	}
	return stdout.String(), nil
}

func resolveRoot(root string) (string, error) {
	if root == "" {
		var err error
		root, err = os.Getwd()
		if err != nil {
			return "", err
		}
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real, nil
	}
	return abs, nil
}
