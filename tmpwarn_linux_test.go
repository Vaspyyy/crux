package main

import (
	"os"
	"testing"
)

// The magic number must match a real tmpfs: /dev/shm is one on Linux.
func TestTmpfsMagic(t *testing.T) {
	if _, err := os.Stat("/dev/shm"); err != nil {
		t.Skip("no /dev/shm")
	}
	if blocks, _, _, ok := tmpfsFill("/dev/shm"); !ok || blocks == 0 {
		t.Errorf("/dev/shm not seen as a tmpfs: ok %v, %d blocks", ok, blocks)
	}
	if _, _, _, ok := tmpfsFill("/proc"); ok {
		t.Error("/proc seen as a tmpfs")
	}
}
