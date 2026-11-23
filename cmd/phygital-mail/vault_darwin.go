//go:build darwin

package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"

	"github.com/zalando/go-keyring"
)

// The locked folder (Phygital Mail): all app data lives inside one encrypted
// disk image, so the database, attachments, outbox and image cache are
// unreadable on disk without the key. The key is random, made once, and kept
// in the macOS Keychain, so the user types no password.
//
//	<base>/Mail.sparsebundle   the encrypted image (AES-256, APFS)
//	<base>/Mail                where it is mounted; this is the data directory
const (
	vaultKeyService = "phygital-mail-vault"
	vaultKeyAccount = "disk-key"
	vaultImageName  = "Mail.sparsebundle"
	vaultMountName  = "Mail"
	vaultVolumeName = "Phygital Mail"
	vaultMaxSize    = "200g" // a ceiling only: a sparse bundle takes the space its files use
	hdiutilPath     = "/usr/bin/hdiutil"
)

var vault struct {
	once sync.Once
	dir  string
	err  error
}

// lockedDataDir opens (and on first use creates) the locked folder under
// base and returns the mounted directory. It is safe to call many times and
// from several processes: an image that is already mounted is used as it is.
func lockedDataDir(base string) (string, error) {
	if !inMain || !inAppBundle() {
		// Tests, `mygo generate` and other loose binaries use the plain
		// folder: they never touch the Keychain or make disk images.
		return base, nil
	}
	vault.once.Do(func() { vault.dir, vault.err = openVault(base) })
	return vault.dir, vault.err
}

// lockedDataPath is where lockedDataDir puts the data directory for base,
// without opening the locked folder or reading the Keychain.
func lockedDataPath(base string) string {
	if !inMain || !inAppBundle() {
		return base
	}
	return filepath.Join(base, vaultMountName)
}

// inAppBundle: this process runs from inside a built .app (the app itself or
// its command-line tool), not a test binary or a build-time helper.
func inAppBundle() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return strings.Contains(exe, ".app/Contents/MacOS/")
}

func openVault(base string) (string, error) {
	if err := os.MkdirAll(base, 0o700); err != nil {
		return "", err
	}
	image := filepath.Join(base, vaultImageName)
	mount := filepath.Join(base, vaultMountName)
	if isMountPoint(mount) {
		return mount, nil
	}
	_, statErr := os.Stat(image)
	exists := statErr == nil
	key, err := keyring.Get(vaultKeyService, vaultKeyAccount)
	switch {
	case err == nil:
	case errors.Is(err, keyring.ErrNotFound) && !exists:
		// First run: make the key, store it, then make the image with it.
		raw := make([]byte, 32)
		if _, err := rand.Read(raw); err != nil {
			return "", err
		}
		key = hex.EncodeToString(raw)
		if err := keyring.Set(vaultKeyService, vaultKeyAccount, key); err != nil {
			return "", fmt.Errorf("locked folder: store the key in the Keychain: %w", err)
		}
	case errors.Is(err, keyring.ErrNotFound):
		// Never make a new key over an existing image: that would hide the mail in it for good.
		return "", fmt.Errorf("locked folder: %s exists but its key is not in the Keychain", image)
	default:
		return "", fmt.Errorf("locked folder: read the key from the Keychain: %w", err)
	}
	if !exists {
		if err := hdiutil(key, "create", "-size", vaultMaxSize, "-type", "SPARSEBUNDLE", "-fs", "APFS",
			"-encryption", "AES-256", "-stdinpass", "-volname", vaultVolumeName, "-quiet", image); err != nil {
			return "", fmt.Errorf("locked folder: create: %w", err)
		}
	}
	if err := os.MkdirAll(mount, 0o700); err != nil {
		return "", err
	}
	if err := hdiutil(key, "attach", image, "-stdinpass", "-nobrowse", "-owners", "on",
		"-mountpoint", mount, "-quiet"); err != nil {
		if isMountPoint(mount) { // another Phygital Mail process mounted it first
			return mount, nil
		}
		return "", fmt.Errorf("locked folder: open: %w", err)
	}
	if !isMountPoint(mount) {
		return "", errors.New("locked folder: the image did not mount")
	}
	return mount, os.Chmod(mount, 0o700)
}

// closeVault locks the folder again. It fails quietly while another process
// (the CLI, the MCP server) still has files open in it; the folder then
// stays open until that process ends or the Mac restarts.
func closeVault() {
	if vault.dir == "" || !isMountPoint(vault.dir) {
		return
	}
	// Waited for, though it costs about half a second of quitting: a
	// detach still running after this process exits would let a quick
	// reopen find the folder mounted, then lose it under the open database.
	_ = exec.Command(hdiutilPath, "detach", vault.dir, "-quiet").Run()
}

// hdiutil runs the system's disk image tool with the key on stdin, never in
// the arguments, where other processes could read it.
func hdiutil(key string, args ...string) error {
	cmd := exec.Command(hdiutilPath, args...)
	cmd.Stdin = bytes.NewReader([]byte(key))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%w: %s", err, bytes.TrimSpace(stderr.Bytes()))
	}
	return nil
}

// isMountPoint: dir is the root of a mounted volume (its device differs from its parent's).
func isMountPoint(dir string) bool {
	var a, b syscall.Stat_t
	if syscall.Stat(dir, &a) != nil || syscall.Stat(filepath.Dir(dir), &b) != nil {
		return false
	}
	return a.Dev != b.Dev
}
