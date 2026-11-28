package main

import (
	"fmt"
	"math"
)

// tmpLine words the warning for a tmpfs of blocks blocks of bsize bytes
// with avail of them free: "" unless it is more than 90 % full.
func tmpLine(blocks, avail, bsize uint64) string {
	if blocks == 0 || avail > blocks {
		return ""
	}
	used := 100 * float64(blocks-avail) / float64(blocks)
	if used <= 90 {
		return ""
	}
	pct := fmt.Sprintf("%.0f%%", math.Round(used))
	if math.Round(used) <= 90 { // 90.4 % reads "90.4%", never "90%"
		pct = fmt.Sprintf("%.1f%%", math.Ceil(used*10)/10)
	}
	free := avail * bsize
	size := fmt.Sprintf("%d KB", free>>10)
	switch {
	case free >= 1<<30:
		size = fmt.Sprintf("%.1f GB", float64(free)/(1<<30))
	case free >= 1<<20:
		size = fmt.Sprintf("%d MB", free>>20)
	}
	return fmt.Sprintf("warning: /tmp %s full, %s free (tmpfs, so it uses RAM); delete temporary files", pct, size)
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
