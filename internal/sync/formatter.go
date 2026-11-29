package sync

import (
	"fmt"
	"time"
)

// Formatter formats a Diff for display.
type Formatter struct{}

// Format renders a single diff line
func (Formatter) Format(d Diff) string {
	arrow := "<-"
	switch d.Dir {
	case Upload:
		arrow = "->"
	case Conflict:
		arrow = "?"
	}
	return fmt.Sprintf("%-8s  local: %-10s %-16s  %-2s  remote: %-10s %-16s  %s",
		d.Dir, formatBytes(d.Local.Size), formatTime(d.Local.Mtime), arrow,
		formatBytes(d.Remote.Size), formatTime(d.Remote.Mtime), d.Path)
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.Local().Format("2006-01-02 15:04")
}

func formatBytes(n int64) string {
	const gb = 1024 * 1024 * 1024
	const mb = 1024 * 1024
	const kb = 1024
	switch {
	case n >= gb:
		return fmt.Sprintf("%.2f GB", float64(n)/float64(gb))
	case n >= mb:
		return fmt.Sprintf("%.2f MB", float64(n)/float64(mb))
	case n >= kb:
		return fmt.Sprintf("%.2f KB", float64(n)/float64(kb))
	default:
		return fmt.Sprintf("%d B", n)
	}
}
