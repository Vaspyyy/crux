package main

import (
	"fmt"
	"syscall"
)

// tmpfsMagic is TMPFS_MAGIC from linux/magic.h.
const tmpfsMagic = 0x01021994

// tmpWarning is a line for the report when the file system holding p is a
// tmpfs more than 90 % full: its files take RAM, and when it is full every
// program that writes temporary files fails. "" otherwise, also when p
// can't be read.
func tmpWarning(p string) string {
	var st syscall.Statfs_t
	if syscall.Statfs(p, &st) != nil || st.Type != tmpfsMagic {
		return ""
	}
	return tmpLine(st.Blocks, st.Bavail, uint64(st.Bsize))
}

// tmpLine words the warning for a tmpfs of blocks blocks of bsize bytes
// with avail of them free.
func tmpLine(blocks, avail, bsize uint64) string {
	if blocks == 0 || avail > blocks {
		return ""
	}
	used := 100 * float64(blocks-avail) / float64(blocks)
	if used <= 90 {
		return ""
	}
	return fmt.Sprintf("warning: /tmp is %.0f%% full, %.1f GB free (tmpfs: its files are RAM); delete temporary files", used, float64(avail*bsize)/(1<<30))
}
