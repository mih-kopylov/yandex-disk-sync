package sync

import (
	"os"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	time.Local = time.UTC
	os.Exit(m.Run())
}

func TestFormatBytes(t *testing.T) {
	cases := []struct {
		in   int64
		want string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{2048, "2.00 KB"},
		{5 * 1024 * 1024, "5.00 MB"},
		{3 * 1024 * 1024 * 1024, "3.00 GB"},
	}
	for _, c := range cases {
		if got := formatBytes(c.in); got != c.want {
			t.Errorf("formatBytes(%d) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestFormatUpload(t *testing.T) {
	d := Diff{
		Path:   "a.jpg",
		Dir:    Upload,
		Local:  FileMeta{Size: 2048, Mtime: time.Date(2026, 4, 18, 13, 0, 0, 0, time.UTC)},
		Remote: FileMeta{Size: 1024, Mtime: time.Date(2026, 4, 17, 12, 0, 0, 0, time.UTC)},
	}

	want := "upload    local: 2.00 KB    2026-04-18 13:00  ->  remote: 1.00 KB    2026-04-17 12:00  a.jpg"
	if got := (Formatter{}).Format(d); got != want {
		t.Errorf("Format() = %q, want %q", got, want)
	}
}

func TestFormatDownload(t *testing.T) {
	d := Diff{
		Path:   "b.txt",
		Dir:    Download,
		Local:  FileMeta{Size: 100, Mtime: time.Date(2026, 4, 17, 12, 0, 0, 0, time.UTC)},
		Remote: FileMeta{Size: 200, Mtime: time.Date(2026, 4, 18, 13, 0, 0, 0, time.UTC)},
	}

	want := "download  local: 100 B      2026-04-17 12:00  <-  remote: 200 B      2026-04-18 13:00  b.txt"
	if got := (Formatter{}).Format(d); got != want {
		t.Errorf("Format() = %q, want %q", got, want)
	}
}

func TestFormatOnlyLocal(t *testing.T) {
	d := Diff{
		Path:  "c.txt",
		Dir:   Upload,
		Local: FileMeta{Size: 512, Mtime: time.Date(2026, 4, 18, 13, 0, 0, 0, time.UTC)},
		// Remote left zero
	}

	want := "upload    local: 512 B      2026-04-18 13:00  ->  remote: 0 B        -                 c.txt"
	if got := (Formatter{}).Format(d); got != want {
		t.Errorf("Format() = %q, want %q", got, want)
	}
}

func TestFormatOnlyRemote(t *testing.T) {
	d := Diff{
		Path:   "d.txt",
		Dir:    Download,
		Remote: FileMeta{Size: 300, Mtime: time.Date(2026, 4, 18, 13, 0, 0, 0, time.UTC)},
		// Local left zero
	}

	want := "download  local: 0 B        -                 <-  remote: 300 B      2026-04-18 13:00  d.txt"
	if got := (Formatter{}).Format(d); got != want {
		t.Errorf("Format() = %q, want %q", got, want)
	}
}

func TestFormatConflict(t *testing.T) {
	d := Diff{
		Path:   "e.bin",
		Dir:    Conflict,
		Local:  FileMeta{Size: 100, Mtime: time.Date(2026, 4, 18, 13, 0, 0, 0, time.UTC)},
		Remote: FileMeta{Size: 200, Mtime: time.Date(2026, 4, 18, 13, 0, 0, 0, time.UTC)},
	}

	want := "conflict  local: 100 B      2026-04-18 13:00  ?   remote: 200 B      2026-04-18 13:00  e.bin"
	if got := (Formatter{}).Format(d); got != want {
		t.Errorf("Format() = %q, want %q", got, want)
	}
}
