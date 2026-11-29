package sync

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mih-kopylov/yandex-disk-sync/internal/disk"
)

func TestScanLocal(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello"), 0o600)
	os.MkdirAll(filepath.Join(dir, "sub"), 0o700)
	os.WriteFile(filepath.Join(dir, "sub", "b.txt"), []byte("world"), 0o600)

	files, err := scanLocal(dir)
	if err != nil {
		t.Fatalf("scanLocal: %v", err)
	}
	if _, ok := files["a.txt"]; !ok {
		t.Error("missing a.txt")
	}
	if _, ok := files["sub/b.txt"]; !ok {
		t.Error("missing sub/b.txt")
	}
	if len(files) != 2 {
		t.Errorf("expected 2 files, got %d", len(files))
	}
}

func TestCompare(t *testing.T) {
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	newer := time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)

	local := map[string]FileMeta{
		"same.txt":     {Size: 1, Mtime: old},
		"upload.txt":   {Size: 2, Mtime: newer},
		"only-local":   {Size: 3, Mtime: old},
		"remote-newer": {Size: 4, Mtime: old},
	}
	remote := map[string]FileMeta{
		"same.txt":     {Size: 1, Mtime: old},
		"upload.txt":   {Size: 2, Mtime: old},
		"only-remote":  {Size: 5, Mtime: old},
		"remote-newer": {Size: 4, Mtime: newer},
	}

	diffs := compare(local, remote)
	byPath := map[string]Direction{}
	metas := map[string]Diff{}
	for _, d := range diffs {
		byPath[d.Path] = d.Dir
		metas[d.Path] = d
	}
	if byPath["same.txt"] != "" {
		t.Errorf("same.txt should not differ")
	}
	if byPath["upload.txt"] != Upload {
		t.Errorf("upload.txt dir = %q, want upload", byPath["upload.txt"])
	}
	if byPath["only-local"] != Upload {
		t.Errorf("only-local dir = %q, want upload", byPath["only-local"])
	}
	if byPath["only-remote"] != Download {
		t.Errorf("only-remote dir = %q, want download", byPath["only-remote"])
	}
	if byPath["remote-newer"] != Download {
		t.Errorf("remote-newer dir = %q, want download", byPath["remote-newer"])
	}

	if got := metas["upload.txt"]; got.Local.Mtime != newer || !got.Remote.Mtime.Equal(old) {
		t.Errorf("upload.txt metas = local %v / remote %v", got.Local.Mtime, got.Remote.Mtime)
	}
	if got := metas["only-local"]; !got.Remote.Mtime.IsZero() {
		t.Errorf("only-local should have zero remote meta, got %v", got.Remote.Mtime)
	}
	if got := metas["only-remote"]; !got.Local.Mtime.IsZero() {
		t.Errorf("only-remote should have zero local meta, got %v", got.Local.Mtime)
	}
	if got := metas["remote-newer"]; !got.Local.Mtime.Equal(old) || !got.Remote.Mtime.Equal(newer) {
		t.Errorf("remote-newer metas = local %v / remote %v", got.Local.Mtime, got.Remote.Mtime)
	}
}

func TestMapRemoteStripsDiskPrefix(t *testing.T) {
	res := []*disk.Resource{
		{Path: "disk:/photos/summer/a.jpg", Modified: time.Date(2026, 4, 18, 13, 0, 0, 0, time.UTC), Size: 100},
		{Path: "disk:/photos/summer/sub/b.jpg", Modified: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), Size: 200},
	}
	files := mapRemote(res, "/photos/summer")
	if _, ok := files["a.jpg"]; !ok {
		t.Errorf("missing a.jpg: %v", files)
	}
	if _, ok := files["sub/b.jpg"]; !ok {
		t.Errorf("missing sub/b.jpg: %v", files)
	}
	if len(files) != 2 {
		t.Errorf("expected 2 files, got %d", len(files))
	}
}

func TestCompareSameSizeRemoteNewer(t *testing.T) {
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	newer := time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)

	local := map[string]FileMeta{"f.txt": {Size: 100, Mtime: old}}
	remote := map[string]FileMeta{"f.txt": {Size: 100, Mtime: newer}}

	diffs := compare(local, remote)
	if len(diffs) != 1 {
		t.Fatalf("expected 1 diff, got %d", len(diffs))
	}
	if diffs[0].Dir != Download {
		t.Errorf("Dir = %q, want download", diffs[0].Dir)
	}
	if diffs[0].Local.Mtime != old || !diffs[0].Remote.Mtime.Equal(newer) {
		t.Errorf("metas = local %v / remote %v", diffs[0].Local.Mtime, diffs[0].Remote.Mtime)
	}
}

func TestCompareSameMtimeDifferentSizeConflict(t *testing.T) {
	mt := time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)

	local := map[string]FileMeta{"f.txt": {Size: 100, Mtime: mt}}
	remote := map[string]FileMeta{"f.txt": {Size: 200, Mtime: mt}}

	diffs := compare(local, remote)
	if len(diffs) != 1 {
		t.Fatalf("expected 1 diff, got %d", len(diffs))
	}
	if diffs[0].Dir != Conflict {
		t.Errorf("Dir = %q, want conflict", diffs[0].Dir)
	}
}

func TestCompareSameMtimeSameSizeNoDiff(t *testing.T) {
	mt := time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)

	local := map[string]FileMeta{"f.txt": {Size: 100, Mtime: mt}}
	remote := map[string]FileMeta{"f.txt": {Size: 100, Mtime: mt}}

	diffs := compare(local, remote)
	if len(diffs) != 0 {
		t.Errorf("expected no diffs, got %d", len(diffs))
	}
}
