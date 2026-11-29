package sync

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/mih-kopylov/yandex-disk-sync/internal/disk"
)

// FileMeta holds the metadata of a file used to compare freshness.
type FileMeta struct {
	Size  int64
	Mtime time.Time
}

// Direction is the target of a sync difference.
type Direction string

const (
	Upload   Direction = "upload"
	Download Direction = "download"
	Conflict Direction = "conflict"
)

// Diff is a single difference between the local and remote trees.
type Diff struct {
	Path   string
	Dir    Direction
	Local  FileMeta // zero if the file exists only remotely
	Remote FileMeta // zero if the file exists only locally
}

func scanLocal(root string) (map[string]FileMeta, error) {
	files := map[string]FileMeta{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = FileMeta{Size: info.Size(), Mtime: info.ModTime()}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

func mapRemote(res []*disk.Resource, base string) map[string]FileMeta {
	files := map[string]FileMeta{}
	base = normalizeRemotePath(base)
	for _, r := range res {
		rel := strings.TrimPrefix(normalizeRemotePath(r.Path), base)
		rel = strings.TrimPrefix(rel, "/")
		files[rel] = FileMeta{Size: r.Size, Mtime: r.Modified}
	}
	return files
}

func compare(local, remote map[string]FileMeta) []Diff {
	var diffs []Diff
	for path, lm := range local {
		rm, ok := remote[path]
		if !ok {
			diffs = append(diffs, Diff{Path: path, Dir: Upload, Local: lm})
			continue
		}
		if lm.Mtime.After(rm.Mtime) {
			diffs = append(diffs, Diff{Path: path, Dir: Upload, Local: lm, Remote: rm})
		} else if lm.Mtime.Equal(rm.Mtime) && lm.Size != rm.Size {
			diffs = append(diffs, Diff{Path: path, Dir: Conflict, Local: lm, Remote: rm})
		}
	}
	for path, rm := range remote {
		lm, ok := local[path]
		if !ok {
			diffs = append(diffs, Diff{Path: path, Dir: Download, Remote: rm})
		} else if rm.Mtime.After(lm.Mtime) {
			diffs = append(diffs, Diff{Path: path, Dir: Download, Local: lm, Remote: rm})
		}
	}
	return diffs
}

// Plan computes the sorted list of differences between a local directory and a
// remote one, listing what must be uploaded and what downloaded.
func Plan(ctx context.Context, client *disk.Client, localRoot, remoteBase string) ([]Diff, error) {
	local, err := scanLocal(localRoot)
	if err != nil {
		return nil, fmt.Errorf("local directory: %w", err)
	}

	remoteRes, err := client.ListAll(ctx, remoteBase)
	if err != nil {
		return nil, fmt.Errorf("remote directory: %w", err)
	}
	remote := mapRemote(remoteRes, remoteBase)

	diffs := compare(local, remote)
	sort.Slice(diffs, func(i, j int) bool { return diffs[i].Path < diffs[j].Path })
	return diffs, nil
}

// normalizeRemotePath strips the "disk:" prefix Yandex adds to resource paths.
func normalizeRemotePath(path string) string {
	return strings.TrimPrefix(strings.TrimSpace(path), "disk:")
}
