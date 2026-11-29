package disk

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
)

type link struct {
	Href   string `json:"href"`
	Method string `json:"method"`
}

// Upload uploads the local file at localPath to the remote path.
func (c *Client) Upload(ctx context.Context, remotePath, localPath string) error {
	q := url.Values{}
	q.Set("path", remotePath)
	q.Set("overwrite", "true")

	var l link
	if err := c.get(ctx, "/resources/upload?"+q.Encode(), &l); err != nil {
		return err
	}

	f, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer f.Close()

	return c.putBody(ctx, l.Href, f)
}

// Download downloads the remote file to localPath.
func (c *Client) Download(ctx context.Context, remotePath, localPath string) error {
	q := url.Values{}
	q.Set("path", remotePath)

	var l link
	if err := c.get(ctx, "/resources/download?"+q.Encode(), &l); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(localPath), 0o755); err != nil {
		return err
	}
	return c.getBody(ctx, l.Href, localPath)
}

// Mkdir creates a remote directory, including any missing parents.
func (c *Client) Mkdir(ctx context.Context, path string) error {
	q := url.Values{}
	q.Set("path", path)

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, c.baseURL+"/resources?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	if err := c.authorize(req); err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("yandex disk api: %s: %s", resp.Status, string(body))
	}
	return nil
}

func (c *Client) putBody(ctx context.Context, href string, body io.Reader) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, href, body)
	if err != nil {
		return err
	}
	if err := c.authorize(req); err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("yandex disk upload: %s: %s", resp.Status, string(b))
	}
	return nil
}

func (c *Client) getBody(ctx context.Context, href, localPath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, href, nil)
	if err != nil {
		return err
	}
	if err := c.authorize(req); err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("yandex disk download: %s: %s", resp.Status, string(b))
	}

	out, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}
