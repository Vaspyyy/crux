package main

import (
	"fmt"
	"math"
)

// tmpLine words the warning for a tmpfs of blocks blocks of bsize bytes
// with avail of them free: "" unless it is more than 90 % full, counting
// the percentage it prints (90.4 % is "90%" and no warning).
func tmpLine(blocks, avail, bsize uint64) string {
	if blocks == 0 || avail > blocks {
		return ""
	}
	pct := math.Round(100 * float64(blocks-avail) / float64(blocks))
	if pct <= 90 {
		return ""
	}
	free := avail * bsize
	size := fmt.Sprintf("%d MB", free>>20)
	if free >= 1<<30 {
		size = fmt.Sprintf("%.1f GB", float64(free)/(1<<30))
	}
	return fmt.Sprintf("warning: /tmp %.0f%% full, %s free (tmpfs, so it uses RAM); delete temporary files", pct, size)
}

// warnLine is the warning as the report's last line, yellow on a colour
// terminal; "" for no warning.
func warnLine(w string, color bool) string {
	if w == "" {
		return ""
	}
	if color {
		return "\x1b[33m" + w + "\x1b[0m\n"
	}
	return w + "\n"
}
