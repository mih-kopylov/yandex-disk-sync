package cli

import (
	"context"
	"fmt"

	"github.com/mih-kopylov/yandex-disk-sync/internal/disk"
	"github.com/mih-kopylov/yandex-disk-sync/internal/sync"
)

// Status compares a local directory with a remote one and reports which files
// need updating and in which direction.
type Status struct{}

func (s *Status) Run(cli *CLI) error {
	ctx := context.Background()
	client := disk.NewClient(cli.tokenProvider())

	diffs, err := sync.Plan(ctx, client, cli.LocalPath(), cli.Remote)
	if err != nil {
		return err
	}

	if len(diffs) == 0 {
		fmt.Println("No differences.")
		return nil
	}

	formatter := sync.Formatter{}
	for _, d := range diffs {
		fmt.Println(formatter.Format(d))
	}
	return nil
}
