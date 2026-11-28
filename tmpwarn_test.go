package main

import "testing"

func TestTmpLine(t *testing.T) {
	const gib, bs = 1 << 30, 4096
	blocks := uint64(32 * gib / bs)
	for _, c := range []struct {
		blocks, avail uint64
		want          string
	}{
		{blocks, 2 * gib / bs, "warning: /tmp 94% full, 2.0 GB free (tmpfs, so it uses RAM); delete temporary files"},
		{blocks, 4 * gib / bs, ""},
		{1000, 96, "warning: /tmp 90.4% full, 384 KB free (tmpfs, so it uses RAM); delete temporary files"},
		{1000, 94, "warning: /tmp 91% full, 376 KB free (tmpfs, so it uses RAM); delete temporary files"},
		{10000, 999, "warning: /tmp 90.1% full, 3 MB free (tmpfs, so it uses RAM); delete temporary files"},
		{1000, 100, ""},
		{blocks, gib / 2 / bs, "warning: /tmp 98% full, 512 MB free (tmpfs, so it uses RAM); delete temporary files"},
		{0, 0, ""},
		{10, 11, ""},
	} {
		if got := tmpLine(c.blocks, c.avail, bs); got != c.want {
			t.Errorf("tmpLine(%d, %d) = %q, want %q", c.blocks, c.avail, got, c.want)
		}
	}
}

func TestWarnLine(t *testing.T) {
	if warnLine("", true) != "" || warnLine("w", false) != "w\n" || warnLine("w", true) != "\x1b[33mw\x1b[0m\n" {
		t.Error("warnLine")
	}
	if got := tmpWarning("/does/not/exist"); got != "" {
		t.Errorf("missing path: %q", got)
	}
}
