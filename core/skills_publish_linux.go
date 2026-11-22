package core

import (
	"os"

	"golang.org/x/sys/unix"
)

// Do not fall back to a plain Rename: even an empty target directory must not be replaced by the create operation.
func publishSkillDir(root *os.Root, from, to string) error {
	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	fd := int(dir.Fd())
	return unix.Renameat2(fd, from, fd, to, unix.RENAME_NOREPLACE)
}
