package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/mih-kopylov/yandex-disk-sync/internal/oauth"
)

// Login authorizes the app against Yandex via the device flow and stores the
// obtained tokens in the config file.
type Login struct{}

func (l *Login) Run(cli *CLI) error {
	oc := oauth.NewClient(cli.ClientID, cli.ClientSecret)

	code, err := oc.RequestDeviceCode(context.Background())
	if err != nil {
		return err
	}

	fmt.Printf("Откройте ссылку и введите код:\n\n%s\n\nКод: %s\n\nОжидание подтверждения...\n",
		code.VerificationURL, code.UserCode)

	tok, err := oc.PollDeviceCode(context.Background(), code)
	if err != nil {
		return err
	}

	cli.Token = tok.AccessToken
	cli.RefreshToken = tok.RefreshToken
	cli.TokenExpiresAt = time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second).Unix()
	if err := cli.Save(); err != nil {
		return err
	}

	fmt.Println("Авторизация успешна, токены сохранены.")
	return nil
}
