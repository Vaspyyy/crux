package main

import "syscall"

// tmpfsMagic is TMPFS_MAGIC from linux/magic.h.
const tmpfsMagic = 0x01021994

// tmpfsFill reads the file system holding p: ok is false when p can't be
// read or isn't on a tmpfs.
func tmpfsFill(p string) (blocks, avail, bsize uint64, ok bool) {
	var st syscall.Statfs_t
	if syscall.Statfs(p, &st) != nil || st.Type != tmpfsMagic {
		return 0, 0, 0, false
	}
	return st.Blocks, st.Bavail, uint64(st.Bsize), true
}

// tmpWarning is the warning for the file system holding p when it is a
// tmpfs more than 90 % full: its files take RAM, and when it is full every
// program that writes temporary files fails. "" otherwise.
func tmpWarning(p string) string {
	blocks, avail, bsize, ok := tmpfsFill(p)
	if !ok {
		return ""
	}
	return tmpLine(blocks, avail, bsize)
}
