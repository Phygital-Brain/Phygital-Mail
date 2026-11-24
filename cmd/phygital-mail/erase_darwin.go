//go:build darwin

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/zalando/go-keyring"
)

// appIdentifier is the bundle identifier in mygo.config.ts: the name the
// system files the app's web caches and preferences under.
const appIdentifier = "io.phygital.mail"

// eraseLocked deletes the locked folder (vault_darwin.go) whose mount path is
// dir: it closes the image if still open, deletes it, then its Keychain key.
// Image before key: openVault refuses an image whose key is gone, so the
// other order could leave a folder that never opens again. A directory that
// is not a locked folder's mount path has nothing here to delete.
func eraseLocked(dir string) error {
	base := filepath.Dir(dir)
	image := filepath.Join(base, vaultImageName)
	if filepath.Base(dir) != vaultMountName {
		return nil
	}
	if _, err := os.Stat(image); err == nil {
		if isMountPoint(dir) {
			// The previous Phygital Mail stopped its backend before relaunching;
			// -force covers one still closing.
			if out, err := exec.Command(hdiutilPath, "detach", dir, "-force", "-quiet").CombinedOutput(); err != nil && isMountPoint(dir) {
				return fmt.Errorf("close the locked folder: %w: %s", err, out)
			}
		}
		if err := os.RemoveAll(image); err != nil {
			return err
		}
	}
	if err := keyring.Delete(vaultKeyService, vaultKeyAccount); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("delete the locked folder's key: %w", err)
	}
	return nil
}

// eraseSystemData deletes, best effort, what macOS keeps for the app outside
// its data directory: the reader's web caches and the app's preferences
// (window size, language). The next start makes them again.
func eraseSystemData() {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	for _, d := range []string{"WebKit", "Caches", "HTTPStorages"} {
		_ = os.RemoveAll(filepath.Join(home, "Library", d, appIdentifier))
	}
	_ = exec.Command("/usr/bin/defaults", "delete", appIdentifier).Run()
}
