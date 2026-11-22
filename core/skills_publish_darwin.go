package core

import (
	"os"

	"golang.org/x/sys/unix"
)

// A plain Rename replaces an existing empty directory. RENAME_EXCL does the existence check and the publish in one atomic step.
func publishSkillDir(root *os.Root, from, to string) error {
	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	fd := int(dir.Fd())
	return unix.RenameatxNp(fd, from, fd, to, unix.RENAME_EXCL)
}
