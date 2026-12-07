package runtime

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MichaelKinsy/PiG/chord/next/contracts"
	"github.com/Pi-in-Go/piggy/internal/things"
)

const (
	WorkspaceKindCoding  = "p4.coding.coding"
	WorkspaceKindProject = "p4.coding.project"

	// Limits for Coding Project inputs and total live projects under Coding.
	// Upstream: apps/p4/plugins/coding/contract.ts:18-22 (folder <=4096, machine <=200),
	// things name <=200; Piggy caps model <=200 and live projects <=200.
	MaxCodingProjects       = 200
	MaxCodingProjectName    = 200
	MaxCodingProjectFolder  = 4096
	MaxCodingProjectModel   = 200
	MaxCodingProjectMachine = 200
)

// CodingProject is one Project workspace below the Coding workspace,
// backed by *things.World (<dataDir>/things.db).
// Upstream: apps/p4/plugins/coding/contract.ts:32-41, project.ts:32-66.
type CodingProject struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Folder  string `json:"folder"`
	Model   string `json:"model,omitempty"`
	Machine string `json:"machine,omitempty"`
	Parent  string `json:"parent"`
}

// CodingTree is the live workspace tree rooted at the Coding workspace.
// Upstream: apps/p4/plugins/coding/starter.ts:70, coding-kind.ts:11, project.ts:32.
type CodingTree struct {
	CodingID   string          `json:"codingId"`
	CodingName string          `json:"codingName"`
	Projects   []CodingProject `json:"projects"`
}

// registerCodingWorkspaceKinds registers p4.coding.coding and p4.coding.project
// in w and ensures one starter 'Coding' workspace exists under Pi
// (upstream apps/p4/plugins/coding/contract.ts:32-49, starter.ts:70).
func (r *Runtime) registerCodingWorkspaceKinds(w *things.World) error {
	if w == nil {
		return nil
	}
	codingKind, err := things.DefineWorkspace(WorkspaceKindCoding, things.WorkspaceKindInfo{
		Leaf:   false,
		Makers: things.MakersPeople,
		Input:  contracts.Obj(),
		DefaultTicks: things.DefaultTicks{
			Everyone: []string{things.MakeTick(WorkspaceKindProject), things.MakeTick("p4.sessions.session")},
		},
	})
	if err != nil {
		return fmt.Errorf("define coding workspace kind: %w", err)
	}
	w.RegisterWorkspaceKind(codingKind)

	projectKind, err := things.DefineWorkspace(WorkspaceKindProject, things.WorkspaceKindInfo{
		Leaf:   false,
		Makers: things.MakersPeople,
		MadeIn: []string{WorkspaceKindCoding},
		Input:  contracts.Obj(),
		DefaultTicks: things.DefaultTicks{
			Everyone: []string{
				things.MakeTick("p4.sessions.session"),
				things.MakeTick("p4.notes.notes"),
				things.TickLink,
				things.TickHide,
				things.TickRename,
			},
			Agents: []string{things.MakeTick("p4.notes.notes")},
		},
	})
	if err != nil {
		return fmt.Errorf("define project workspace kind: %w", err)
	}
	w.RegisterWorkspaceKind(projectKind)

	// Starter pass (upstream apps/p4/plugins/coding/starter.ts:70-108):
	// idempotently create one starter 'Coding' workspace under Pi if none exists.
	if _, err := r.ensureCodingWorkspace(w); err != nil {
		return err
	}
	return nil
}

func (r *Runtime) ensureCodingWorkspace(w *things.World) (string, error) {
	owner := things.PersonCaller(w.MachineOwner())
	children, err := w.WorkspaceChildren(owner, w.Pi())
	if err != nil {
		return "", err
	}
	for _, ch := range children {
		if ch.Kind == WorkspaceKindCoding {
			return ch.Workspace, nil
		}
	}
	wsID, err := w.MakeWorkspace(things.ServerCaller(), w.Pi(), WorkspaceKindCoding, "Coding", nil, things.Without{})
	if err != nil {
		return "", fmt.Errorf("starter coding workspace: %w", err)
	}
	if r.thingsRunner != nil {
		_ = r.thingsRunner.RunPending(context.Background())
	}
	return wsID, nil
}

// ListCodingTree returns the Coding root workspace and its Project children.
// Upstream: apps/p4/plugins/coding/rail-tree.tsx:49, project-screen.tsx:20.
func (r *Runtime) ListCodingTree() (CodingTree, error) {
	if r == nil {
		return CodingTree{}, errors.New("runtime not initialized")
	}
	w := r.ThingsWorld()
	if w == nil {
		return CodingTree{}, errors.New("things world not initialized")
	}
	codingID, err := r.ensureCodingWorkspace(w)
	if err != nil {
		return CodingTree{}, err
	}
	owner := things.PersonCaller(w.MachineOwner())
	codingInfo, err := w.WorkspaceInfo(owner, codingID)
	if err != nil {
		return CodingTree{}, err
	}
	children, err := w.WorkspaceChildren(owner, codingID)
	if err != nil {
		return CodingTree{}, err
	}
	projects := make([]CodingProject, 0, len(children))
	for _, ch := range children {
		if ch.Kind != WorkspaceKindProject {
			continue
		}
		info, err := w.WorkspaceInfo(owner, ch.Workspace)
		if err != nil || info == nil {
			continue
		}
		proj := CodingProject{
			ID:     info.Workspace,
			Name:   info.Name,
			Parent: codingID,
		}
		if m, ok := info.Summary.(map[string]any); ok {
			if s, ok := m["folder"].(string); ok {
				proj.Folder = s
			}
			if s, ok := m["model"].(string); ok {
				proj.Model = s
			}
			if s, ok := m["machine"].(string); ok {
				proj.Machine = s
			}
		}
		projects = append(projects, proj)
	}
	return CodingTree{
		CodingID:   codingID,
		CodingName: codingInfo.Name,
		Projects:   projects,
	}, nil
}

// CreateCodingProject validates ProjectInput (upstream apps/p4/plugins/coding/contract.ts:18-22,
// project.ts:32-66) and creates a Project workspace under Coding in *things.World.
func (r *Runtime) CreateCodingProject(name, folder, model, machine string) (CodingProject, error) {
	if r == nil {
		return CodingProject{}, errors.New("runtime not initialized")
	}
	w := r.ThingsWorld()
	if w == nil {
		return CodingProject{}, errors.New("things world not initialized")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return CodingProject{}, errors.New("A name is needed.")
	}
	if len(name) > MaxCodingProjectName {
		return CodingProject{}, fmt.Errorf("project name must be at most %d characters", MaxCodingProjectName)
	}
	model = strings.TrimSpace(model)
	if len(model) > MaxCodingProjectModel {
		return CodingProject{}, fmt.Errorf("project model must be at most %d characters", MaxCodingProjectModel)
	}
	machine = strings.TrimSpace(machine)
	if len(machine) > MaxCodingProjectMachine {
		return CodingProject{}, fmt.Errorf("project machine must be at most %d characters", MaxCodingProjectMachine)
	}
	folder = strings.TrimSpace(folder)
	if !strings.HasPrefix(folder, "/") || len(folder) > MaxCodingProjectFolder {
		return CodingProject{}, errors.New("A full path, starting with /.")
	}
	cleanFolder := filepath.Clean(folder)
	if !strings.HasPrefix(cleanFolder, "/") {
		return CodingProject{}, errors.New("A full path, starting with /.")
	}
	resolvedFolder, err := filepath.EvalSymlinks(cleanFolder)
	if err != nil {
		return CodingProject{}, fmt.Errorf("folder not accessible: %w", err)
	}
	resolvedFolder = filepath.Clean(resolvedFolder)
	if len(resolvedFolder) > MaxCodingProjectFolder || !strings.HasPrefix(resolvedFolder, "/") {
		return CodingProject{}, errors.New("A full path, starting with /.")
	}
	// Confine directory verification with os.Root on the resolved path so a retargeted symlink cannot escape.
	root, err := os.OpenRoot(resolvedFolder)
	if err != nil {
		return CodingProject{}, fmt.Errorf("folder not accessible: %w", err)
	}
	_ = root.Close()

	r.projectMu.Lock()
	defer r.projectMu.Unlock()

	codingID, err := r.ensureCodingWorkspace(w)
	if err != nil {
		return CodingProject{}, err
	}
	owner := things.PersonCaller(w.MachineOwner())
	children, err := w.WorkspaceChildren(owner, codingID)
	if err != nil {
		return CodingProject{}, err
	}
	liveProjects := 0
	for _, ch := range children {
		if ch.Kind == WorkspaceKindProject {
			liveProjects++
		}
	}
	if liveProjects >= MaxCodingProjects {
		return CodingProject{}, fmt.Errorf("project limit reached (max %d)", MaxCodingProjects)
	}

	wsID, err := w.MakeWorkspace(owner, codingID, WorkspaceKindProject, name, nil, things.Without{})
	if err != nil {
		return CodingProject{}, err
	}
	summary := map[string]any{
		"folder": resolvedFolder,
	}
	if model != "" {
		summary["model"] = model
	}
	if machine != "" {
		summary["machine"] = machine
	}
	_ = w.SetFacts(wsID, 0, things.AttentionNone, summary, 1)
	if r.thingsRunner != nil {
		_ = r.thingsRunner.RunPending(context.Background())
	}
	return CodingProject{
		ID:      wsID,
		Name:    name,
		Folder:  resolvedFolder,
		Model:   model,
		Machine: machine,
		Parent:  codingID,
	}, nil
}

// GetCodingProject returns one Project workspace by ID, or ErrCodingProjectNotFound if gone/archived.
// Upstream: apps/p4/plugins/coding/project-screen.tsx:28.
var ErrCodingProjectNotFound = errors.New("project not found")

func (r *Runtime) GetCodingProject(id string) (CodingProject, error) {
	if r == nil {
		return CodingProject{}, errors.New("runtime not initialized")
	}
	w := r.ThingsWorld()
	if w == nil {
		return CodingProject{}, errors.New("things world not initialized")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return CodingProject{}, ErrCodingProjectNotFound
	}
	owner := things.PersonCaller(w.MachineOwner())
	info, err := w.WorkspaceInfo(owner, id)
	if err != nil || info == nil || info.Kind != WorkspaceKindProject {
		return CodingProject{}, ErrCodingProjectNotFound
	}
	proj := CodingProject{
		ID:     info.Workspace,
		Name:   info.Name,
		Parent: info.Parent,
	}
	if m, ok := info.Summary.(map[string]any); ok {
		if s, ok := m["folder"].(string); ok {
			proj.Folder = s
		}
		if s, ok := m["model"].(string); ok {
			proj.Model = s
		}
		if s, ok := m["machine"].(string); ok {
			proj.Machine = s
		}
	}
	return proj, nil
}

// RenameCodingProject renames a Project workspace in *things.World.
func (r *Runtime) RenameCodingProject(id, name string) (CodingProject, error) {
	if r == nil {
		return CodingProject{}, errors.New("runtime not initialized")
	}
	w := r.ThingsWorld()
	if w == nil {
		return CodingProject{}, errors.New("things world not initialized")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return CodingProject{}, errors.New("A name is needed.")
	}
	proj, err := r.GetCodingProject(id)
	if err != nil {
		return CodingProject{}, err
	}
	owner := things.PersonCaller(w.MachineOwner())
	if err := w.RenameWorkspace(owner, proj.Parent, proj.ID, name); err != nil {
		return CodingProject{}, err
	}
	proj.Name = name
	return proj, nil
}

// ArchiveCodingProject archives a Project workspace in *things.World.
func (r *Runtime) ArchiveCodingProject(id string) error {
	if r == nil {
		return errors.New("runtime not initialized")
	}
	w := r.ThingsWorld()
	if w == nil {
		return errors.New("things world not initialized")
	}
	proj, err := r.GetCodingProject(id)
	if err != nil {
		return err
	}
	owner := things.PersonCaller(w.MachineOwner())
	_, err = w.ArchiveWorkspace(owner, proj.Parent, proj.ID, true)
	return err
}
