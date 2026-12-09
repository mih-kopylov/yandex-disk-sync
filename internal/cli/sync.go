package cli

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mih-kopylov/yandex-disk-sync/internal/disk"
	"github.com/mih-kopylov/yandex-disk-sync/internal/sync"
)

// Sync applies the differences between a local directory and a remote one,
// uploading and downloading files as needed.
type Sync struct{}

func (s *Sync) Run(cli *CLI) error {
	ctx := context.Background()
	client := disk.NewClient(cli.tokenProvider())

	localRoot := cli.LocalPath()
	diffs, err := sync.Plan(ctx, client, localRoot, cli.Remote)
	if err != nil {
		return err
	}

	formatter := sync.Formatter{}
	for _, d := range diffs {
		fmt.Println(formatter.Format(d))
	}

	if len(diffs) == 0 {
		fmt.Println("No differences")
		return nil
	}

	for _, d := range diffs {
		switch d.Dir {
		case sync.Upload:
			if err := s.upload(ctx, client, localRoot, cli.Remote, d.Path); err != nil {
				return fmt.Errorf("upload %s: %w", d.Path, err)
			}
			fmt.Printf("uploaded   %s\n", d.Path)
		case sync.Download:
			err := s.download(cli, localRoot, d, client, ctx)
			if err != nil {
				return fmt.Errorf("download %s: %w", d.Path, err)
			}
			fmt.Printf("downloaded %s\n", d.Path)
		case sync.Conflict:
			err := s.conflict(cli, d, ctx, client, localRoot)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *Sync) download(cli *CLI, localRoot string, d sync.Diff, client *disk.Client, ctx context.Context) error {
	localFile := filepath.Join(localRoot, d.Path)
	if err := client.Download(ctx, joinRemote(cli.Remote, d.Path), localFile); err != nil {
		return fmt.Errorf("download %s: %w", d.Path, err)
	}
	if err := os.Chtimes(localFile, d.Remote.Mtime, d.Remote.Mtime); err != nil {
		return fmt.Errorf("set mtime %s: %w", d.Path, err)
	}
	return nil
}

func (s *Sync) conflict(cli *CLI, d sync.Diff, ctx context.Context, client *disk.Client, localRoot string) error {
	dir, err := resolveConflict(d)
	if err != nil {
		return err
	}
	switch dir {
	case sync.Upload:
		if err := s.upload(ctx, client, localRoot, cli.Remote, d.Path); err != nil {
			return fmt.Errorf("upload %s: %w", d.Path, err)
		}
		fmt.Printf("uploaded   %s\n", d.Path)
	case sync.Download:
		err := s.download(cli, localRoot, d, client, ctx)
		if err != nil {
			return fmt.Errorf("download %s: %w", d.Path, err)
		}
		fmt.Printf("downloaded %s\n", d.Path)
	}
	return nil
}

func (s *Sync) upload(ctx context.Context, client *disk.Client, localRoot, remoteRoot, rel string) error {
	remote := joinRemote(remoteRoot, rel)
	if err := ensureRemoteDirs(ctx, client, remoteRoot, filepath.Dir(rel)); err != nil {
		return err
	}
	if err := client.Upload(ctx, remote, filepath.Join(localRoot, rel)); err != nil {
		return err
	}
	// Yandex stamps the remote file with the upload time; align the local
	// mtime so a subsequent status run reports no difference.
	res, err := client.Resource(ctx, remote, false)
	if err != nil {
		return err
	}
	if !res.Modified.IsZero() {
		if err := os.Chtimes(filepath.Join(localRoot, rel), res.Modified, res.Modified); err != nil {
			return err
		}
	}
	return nil
}

func joinRemote(root, rel string) string {
	return strings.TrimSuffix(root, "/") + "/" + filepath.ToSlash(rel)
}

// ensureRemoteDirs creates the remote directories for the given relative path.
func ensureRemoteDirs(ctx context.Context, client *disk.Client, root, relDir string) error {
	if relDir == "." || relDir == "" {
		return nil
	}
	dirs := strings.Split(filepath.ToSlash(relDir), "/")
	cur := strings.TrimSuffix(root, "/")
	for _, d := range dirs {
		if d == "" {
			continue
		}
		cur += "/" + d
		if err := client.Mkdir(ctx, cur); err != nil {
			return fmt.Errorf("mkdir %s: %w", cur, err)
		}
	}
	return nil
}

// resolveConflict asks the user which of the conflicting files is authoritative
// and returns the direction to synchronize.
func resolveConflict(d sync.Diff) (sync.Direction, error) {
	formatter := sync.Formatter{}
	fmt.Printf("Conflict: %s\n", d.Path)
	fmt.Println(formatter.Format(d))
	fmt.Printf("Choose source (l = local, r = remote): ")

	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	switch strings.ToLower(strings.TrimSpace(line)) {
	case "l":
		return sync.Upload, nil
	case "r":
		return sync.Download, nil
	default:
		return "", fmt.Errorf("invalid choice %q: expected 'l' or 'r'", line)
	}
}
