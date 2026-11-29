package cli

import (
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/alecthomas/kong"

	"github.com/mih-kopylov/yandex-disk-sync/internal/config"
	"github.com/mih-kopylov/yandex-disk-sync/internal/oauth"
)

// CLI is the root of the command-line interface.
type CLI struct {
	config.Config `embed:""`
	ConfigFile    string `help:"Path to config file with defaults." default:"" name:"config"`
	Status        Status `cmd:"" help:"Show disk quota and root resources."`
	Sync          Sync   `cmd:"" help:"Synchronize a local directory with Yandex Disk."`
	Login         Login  `cmd:"" help:"Authorize the app and store tokens."`

	tokenMu sync.Mutex
}

// tokenProvider returns a function that yields a valid access token, refreshing
// an expired one via the stored refresh token.
func (c *CLI) tokenProvider() func() (string, error) {
	return func() (string, error) {
		c.tokenMu.Lock()
		defer c.tokenMu.Unlock()

		if c.Token != "" && c.TokenExpiresAt > time.Now().Unix() {
			return c.Token, nil
		}
		if c.RefreshToken == "" {
			return "", fmt.Errorf("access token is expired and no refresh token is stored; run 'login'")
		}

		oc := oauth.NewClient(c.ClientID, c.ClientSecret)
		tok, err := oc.Refresh(context.Background(), c.RefreshToken)
		if err != nil {
			return "", err
		}
		c.Token = tok.AccessToken
		c.RefreshToken = tok.RefreshToken
		c.TokenExpiresAt = time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second).Unix()
		if err := c.Save(); err != nil {
			return "", err
		}
		return c.Token, nil
	}
}

// Run parses args, loads the config with the priority flag > env > config file
// and executes the selected command.
func Run(args []string, stdout, stderr io.Writer) error {
	cli := &CLI{}
	parser, err := kong.New(cli,
		kong.Name("yandex-disk-sync"),
		kong.Description("Synchronize a local directory with Yandex Disk."),
		kong.UsageOnError(),
		kong.Writers(stdout, stderr),
	)
	if err != nil {
		return err
	}

	ctx, err := parser.Parse(args)
	if err != nil {
		return err
	}

	if ctx.Command() == "login" {
		if err := cli.Config.LoadAuth(cli.ConfigFile); err != nil {
			return err
		}
		return ctx.Run(cli)
	}

	if err := cli.Config.Load(cli.ConfigFile); err != nil {
		return err
	}
	return ctx.Run(cli)
}
