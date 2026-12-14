package fusefs

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/MrJc01/crom-crompressor-ar/internal/vault"
)

func TestUnmountClean_NoStaleMountLeftBehind(t *testing.T) {
	// UnmountClean on an unmounted directory must be a safe no-op.
	empty := t.TempDir()
	if err := UnmountClean(empty); err != nil {
		t.Fatalf("UnmountClean on unmounted dir returned error: %v", err)
	}

	// Mount a real temporary vault via FUSE, verify healthy, unmount cleanly,
	// and verify the parent directory remains fully accessible and unmounted.
	parent := t.TempDir()
	mp := filepath.Join(parent, "CromArTest")
	root := filepath.Join(parent, "vault")

	st, err := vault.LoadStore(root)
	if err != nil {
		t.Fatalf("LoadStore: %v", err)
	}
	srv, _, err := MountServerStore(mp, st, "", false)
	if err != nil {
		t.Skipf("FUSE unavailable in this environment: %v", err)
	}
	go srv.Serve()
	if err := srv.WaitMount(); err != nil {
		t.Fatalf("WaitMount: %v", err)
	}
	if !IsMountedHealthy(mp) {
		t.Fatalf("expected %s to be mounted healthy", mp)
	}

	if err := UnmountClean(mp); err != nil {
		t.Fatalf("UnmountClean failed: %v", err)
	}
	if IsMounted(mp) {
		t.Fatalf("mountpoint %s still present in /proc/mounts after UnmountClean", mp)
	}
	// Parent dir and mountpoint dir itself must both stat cleanly without ENOTCONN.
	if _, err := os.ReadDir(parent); err != nil {
		t.Fatalf("parent dir unreadable after unmount: %v", err)
	}
	if _, err := os.Stat(mp); err != nil {
		t.Fatalf("mountpoint dir stat failed after unmount: %v", err)
	}
}
