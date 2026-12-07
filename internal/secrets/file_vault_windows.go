//go:build windows

package secrets

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func readKeyFile(path string) (string, []byte, error) {
	dirPath := filepath.Dir(path)
	dirHandle, err := openWindowsNoFollow(dirPath, windows.FILE_FLAG_BACKUP_SEMANTICS)
	if err != nil {
		return "", nil, err
	}
	if dirHandle == windows.InvalidHandle {
		return "", nil, SecretError(ErrKeyMissing)
	}

	keyBuf := make([]byte, keyFileBytes+1)
	defer ZeroBytes(keyBuf)

	err = func() error {
		defer windows.CloseHandle(dirHandle)
		var dirInfo windows.ByHandleFileInformation
		if err := windows.GetFileInformationByHandle(dirHandle, &dirInfo); err != nil {
			return err
		}
		if (dirInfo.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY) == 0 ||
			(dirInfo.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT) != 0 {
			return SecretError(ErrAccessDenied)
		}
		if err := verifyOwnerAndProtectedDACL(dirHandle); err != nil {
			return err
		}
		return readWindowsKeyContents(path, dirInfo, keyBuf)
	}()
	if err != nil {
		return "", nil, err
	}

	keyBytes := keyBuf[len(keyFileHeader):keyFileBytes]
	sum := sha256.Sum256(keyBytes)
	out := make([]byte, SecretKeyBytes)
	copy(out, keyBytes)
	return hex.EncodeToString(sum[:]), out, nil
}

func readWindowsKeyContents(path string, openedDir windows.ByHandleFileInformation, keyBuf []byte) error {
	fileHandle, err := openWindowsNoFollow(path, 0)
	if err != nil {
		return err
	}
	if fileHandle == windows.InvalidHandle {
		return SecretError(ErrKeyMissing)
	}
	defer windows.CloseHandle(fileHandle)

	// Re-verify the containing directory path still names the exact private
	// directory we opened (same volume serial + file index, not a reparse point).
	curDirHandle, err := openWindowsNoFollow(filepath.Dir(path), windows.FILE_FLAG_BACKUP_SEMANTICS)
	if err != nil {
		return err
	}
	if curDirHandle == windows.InvalidHandle {
		return SecretError(ErrKeyMissing)
	}
	var curDirInfo windows.ByHandleFileInformation
	err = windows.GetFileInformationByHandle(curDirHandle, &curDirInfo)
	_ = windows.CloseHandle(curDirHandle)
	if err != nil {
		return err
	}
	if (curDirInfo.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT) != 0 ||
		curDirInfo.VolumeSerialNumber != openedDir.VolumeSerialNumber ||
		curDirInfo.FileIndexHigh != openedDir.FileIndexHigh ||
		curDirInfo.FileIndexLow != openedDir.FileIndexLow {
		return SecretError(ErrAccessDenied)
	}

	// Reject pipes/devices; only regular disk files are accepted.
	fileType, err := windows.GetFileType(fileHandle)
	if err != nil || fileType != windows.FILE_TYPE_DISK {
		return SecretError(ErrAccessDenied)
	}

	var fileInfo windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(fileHandle, &fileInfo); err != nil {
		return err
	}
	fileSize := (uint64(fileInfo.FileSizeHigh) << 32) | uint64(fileInfo.FileSizeLow)
	if (fileInfo.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY) != 0 ||
		(fileInfo.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT) != 0 ||
		fileSize != uint64(keyFileBytes) {
		return SecretError(ErrAccessDenied)
	}
	if err := verifyOwnerAndProtectedDACL(fileHandle); err != nil {
		return err
	}

	// Read up to keyFileBytes+1 bytes to detect growth between stat and read.
	total := 0
	for total < len(keyBuf) {
		var n uint32
		rerr := windows.ReadFile(fileHandle, keyBuf[total:], &n, nil)
		if n > 0 {
			total += int(n)
		}
		if rerr != nil {
			if errors.Is(rerr, windows.ERROR_HANDLE_EOF) {
				break
			}
			return rerr
		}
		if n == 0 {
			break
		}
	}
	if total != keyFileBytes || !bytes.Equal(keyBuf[:len(keyFileHeader)], keyFileHeader[:]) {
		return SecretError(ErrAccessDenied)
	}
	return nil
}

// openWindowsNoFollow opens path read-only with FILE_FLAG_OPEN_REPARSE_POINT so
// symlinks and junctions are opened without following them and subsequently
// rejected by the FILE_ATTRIBUTE_REPARSE_POINT check.
func openWindowsNoFollow(path string, extraFlags uint32) (windows.Handle, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return windows.InvalidHandle, err
	}
	h, err := windows.CreateFile(
		p,
		windows.GENERIC_READ|windows.READ_CONTROL,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_FLAG_OPEN_REPARSE_POINT|extraFlags,
		0,
	)
	if err == nil {
		return h, nil
	}
	switch {
	case errors.Is(err, windows.ERROR_FILE_NOT_FOUND),
		errors.Is(err, windows.ERROR_PATH_NOT_FOUND):
		return windows.InvalidHandle, nil
	case errors.Is(err, windows.ERROR_ACCESS_DENIED),
		errors.Is(err, windows.ERROR_SHARING_VIOLATION),
		errors.Is(err, windows.ERROR_CANT_ACCESS_FILE),
		errors.Is(err, windows.ERROR_REPARSE_TAG_INVALID),
		errors.Is(err, windows.ERROR_INVALID_NAME):
		return windows.InvalidHandle, SecretError(ErrAccessDenied)
	default:
		return windows.InvalidHandle, err
	}
}

func currentUserSID() (*windows.SID, error) {
	token, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return nil, err
	}
	defer token.Close()
	tu, err := token.GetTokenUser()
	if err != nil {
		return nil, err
	}
	return tu.User.Sid.Copy()
}

// setOwnerOnlyACL applies a protected owner-only DACL (no inherited ACEs;
// full control granted solely to the current user's SID) to path.
func setOwnerOnlyACL(path string) error {
	userSID, err := currentUserSID()
	if err != nil {
		return err
	}
	entries := []windows.EXPLICIT_ACCESS{
		{
			AccessPermissions: windows.GENERIC_ALL,
			AccessMode:        windows.GRANT_ACCESS,
			Inheritance:       windows.NO_INHERITANCE,
			Trustee: windows.TRUSTEE{
				TrusteeForm:  windows.TRUSTEE_IS_SID,
				TrusteeType:  windows.TRUSTEE_IS_USER,
				TrusteeValue: windows.TrusteeValueFromSID(userSID),
			},
		},
	}
	acl, err := windows.ACLFromEntries(entries, nil)
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(
		path,
		windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil,
		nil,
		acl,
		nil,
	)
}

// verifyOwnerAndProtectedDACL checks that handle is owned by the current user
// (when available) and carries a protected DACL with no inherited permissions.
func verifyOwnerAndProtectedDACL(handle windows.Handle) error {
	userSID, err := currentUserSID()
	if err != nil {
		return err
	}
	sd, err := windows.GetSecurityInfo(
		handle,
		windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION,
	)
	if err != nil {
		if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			return SecretError(ErrAccessDenied)
		}
		return err
	}
	owner, _, err := sd.Owner()
	if err != nil {
		return SecretError(ErrAccessDenied)
	}
	if owner == nil || !owner.Equals(userSID) {
		return SecretError(ErrAccessDenied)
	}
	ctrl, _, err := sd.Control()
	if err != nil {
		return SecretError(ErrAccessDenied)
	}
	if (ctrl & windows.SE_DACL_PROTECTED) == 0 {
		return SecretError(ErrAccessDenied)
	}
	dacl, _, err := sd.DACL()
	if err != nil || dacl == nil {
		return SecretError(ErrAccessDenied)
	}
	return nil
}

func createKey(path string, material []byte) error {
	dir := filepath.Dir(path)
	if exists, err := lstatExists(dir); err != nil {
		return err
	} else if exists {
		return nil
	}
	staged, err := os.MkdirTemp(filepath.Dir(dir), ".secrets-key-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(staged) }()

	if err := setOwnerOnlyACL(staged); err != nil {
		return err
	}
	if err := writeKeyFile(filepath.Join(staged, keyFileName), material); err != nil {
		return err
	}
	if exists, err := lstatExists(dir); err != nil {
		return err
	} else if exists {
		return nil
	}
	if err := os.Rename(staged, dir); err != nil {
		if exists, statErr := lstatExists(dir); statErr == nil && exists {
			return nil
		}
		return err
	}
	return nil
}

func writeKeyFile(path string, material []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	keyBuf := make([]byte, keyFileBytes)
	defer func() {
		ZeroBytes(keyBuf)
		_ = f.Close()
	}()

	if err := fillKeyFileBuffer(keyBuf, material); err != nil {
		return err
	}
	if _, err := f.Write(keyBuf); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return setOwnerOnlyACL(path)
}

// syncDirectory is a no-op on Windows (matching internal/base/files_windows.go:48),
// since Windows does not support FlushFileBuffers on directory handles without
// administrative privileges.
func syncDirectory(_ string) error {
	return nil
}
