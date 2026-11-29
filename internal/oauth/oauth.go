package oauth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const baseURL = "https://oauth.yandex.ru"

const scope = "cloud_api:disk.read cloud_api:disk.write"

// DeviceCode is the response of the device authorization request.
type DeviceCode struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURL string `json:"verification_url"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

// Token is the OAuth token response.
type Token struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

// Client performs Yandex OAuth device flow and token refresh.
type Client struct {
	clientID     string
	clientSecret string
	httpClient   *http.Client
}

// NewClient builds an OAuth client with the given application credentials.
func NewClient(clientID, clientSecret string) *Client {
	return &Client{
		clientID:     clientID,
		clientSecret: clientSecret,
		httpClient:   &http.Client{Timeout: 30 * time.Second},
	}
}

// RequestDeviceCode starts a device authorization flow and returns the code
// the user must enter at the verification URL.
func (c *Client) RequestDeviceCode(ctx context.Context) (*DeviceCode, error) {
	form := url.Values{}
	form.Set("client_id", c.clientID)
	form.Set("scope", scope)

	var out DeviceCode
	if err := c.postForm(ctx, "/device/code", form, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PollDeviceCode polls the token endpoint until the user grants access or the
// device code expires.
func (c *Client) PollDeviceCode(ctx context.Context, code *DeviceCode) (*Token, error) {
	expires := time.Now().Add(time.Duration(code.ExpiresIn) * time.Second)
	for {
		tok, err := c.exchangeDeviceCode(ctx, code.DeviceCode)
		if err != nil {
			if isPending(err) && time.Now().Before(expires) {
				time.Sleep(time.Duration(code.Interval) * time.Second)
				continue
			}
			return nil, err
		}
		return tok, nil
	}
}

// Refresh exchanges a refresh token for a new access/refresh token pair.
func (c *Client) Refresh(ctx context.Context, refreshToken string) (*Token, error) {
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refreshToken)
	form.Set("client_id", c.clientID)
	form.Set("client_secret", c.clientSecret)

	var out Token
	if err := c.postForm(ctx, "/token", form, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) exchangeDeviceCode(ctx context.Context, deviceCode string) (*Token, error) {
	form := url.Values{}
	form.Set("grant_type", "device_code")
	form.Set("code", deviceCode)
	form.Set("client_id", c.clientID)
	form.Set("client_secret", c.clientSecret)

	var out Token
	if err := c.postForm(ctx, "/token", form, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) postForm(ctx context.Context, path string, form url.Values, out interface{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+path, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Basic "+basicAuth(c.clientID, c.clientSecret))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var e apiError
		if jsonErr := json.Unmarshal(body, &e); jsonErr == nil && e.Code != "" {
			return &e
		}
		return fmt.Errorf("oauth api: %s: %s", resp.Status, string(body))
	}
	return json.Unmarshal(body, out)
}

func basicAuth(clientID, clientSecret string) string {
	return base64.StdEncoding.EncodeToString([]byte(clientID + ":" + clientSecret))
}

type apiError struct {
	Code             string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

func (e *apiError) Error() string {
	return fmt.Sprintf("oauth api: %s: %s", e.Code, e.ErrorDescription)
}

func isPending(err error) bool {
	var e *apiError
	if as, ok := err.(*apiError); ok {
		e = as
	}
	return e != nil && e.Code == "authorization_pending"
}
