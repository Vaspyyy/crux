package main

import "testing"

func TestTmpLine(t *testing.T) {
	const gib = 1 << 30
	for _, c := range []struct {
		blocks, avail uint64
		want          string
	}{
		{32 * gib / 4096, 2 * gib / 4096, "warning: /tmp is 94% full, 2.0 GB free (tmpfs: its files are RAM); delete temporary files"},
		{32 * gib / 4096, 4 * gib / 4096, ""},
		{0, 0, ""},
		{10, 11, ""},
	} {
		if got := tmpLine(c.blocks, c.avail, 4096); got != c.want {
			t.Errorf("tmpLine(%d, %d) = %q, want %q", c.blocks, c.avail, got, c.want)
		}
	}
	if got := tmpWarning("/does/not/exist"); got != "" {
		t.Errorf("missing path: %q", got)
	}
}
