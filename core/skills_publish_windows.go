package core

import (
	"errors"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Publish relative to the opened root. ReplaceIfExists stays zero, so an existing directory is not overwritten.
func publishSkillDir(root *os.Root, from, to string) error {
	// Keep the os.Root refusal of Windows device names such as NUL and CON, and of paths that escape the root.
	if _, err := root.Lstat(to); !errors.Is(err, os.ErrNotExist) {
		if err == nil {
			return os.ErrExist
		}
		return err
	}
	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	oldName, err := windows.NewNTUnicodeString(from)
	if err != nil {
		return err
	}
	oa := windows.OBJECT_ATTRIBUTES{RootDirectory: windows.Handle(dir.Fd()), ObjectName: oldName, Attributes: windows.OBJ_CASE_INSENSITIVE}
	oa.Length = uint32(unsafe.Sizeof(oa))
	var source windows.Handle
	var status windows.IO_STATUS_BLOCK
	err = windows.NtCreateFile(&source, windows.DELETE|windows.SYNCHRONIZE, &oa, &status, nil, 0,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, windows.FILE_OPEN,
		windows.FILE_DIRECTORY_FILE|windows.FILE_OPEN_REPARSE_POINT|windows.FILE_SYNCHRONOUS_IO_NONALERT, 0, 0)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(source)
	name, err := windows.UTF16FromString(to)
	if err != nil {
		return err
	}
	var info struct {
		ReplaceIfExists uint32
		RootDirectory   windows.Handle
		FileNameLength  uint32
		FileName        [65]uint16 // A Skill ID has at most 64 ASCII characters.
	}
	if len(name) > len(info.FileName) {
		return windows.ERROR_FILENAME_EXCED_RANGE
	}
	info.RootDirectory = windows.Handle(dir.Fd())
	info.FileNameLength = uint32((len(name) - 1) * 2)
	copy(info.FileName[:], name)
	size := uint32(unsafe.Sizeof(info)) // Even a one-character name must include the full fixed header and alignment space.
	return windows.NtSetInformationFile(source, &status, (*byte)(unsafe.Pointer(&info)), size, windows.FileRenameInformation)
}
