package disk

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const defaultBaseURL = "https://cloud-api.yandex.net/v1/disk"

const userAgent = "yandex-disk-sync/0.1"

// Client is a minimal HTTP client for the Yandex Disk REST API.
type Client struct {
	baseURL    string
	token      func() (string, error)
	httpClient *http.Client
}

// NewClient builds a client that obtains the access token via the given
// provider (which may refresh an expired token).
func NewClient(token func() (string, error)) *Client {
	return &Client{
		baseURL: defaultBaseURL,
		token:   token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Resource returns the resource at the given path. Set list to true to fetch
// the children of a folder (first page only).
func (c *Client) Resource(ctx context.Context, path string, list bool) (*Resource, error) {
	return c.resource(ctx, path, list, 0)
}

// ListChildren returns all children of the folder at path, following pagination.
func (c *Client) ListChildren(ctx context.Context, path string) ([]*Resource, error) {
	const pageSize = 100
	var items []*Resource
	for offset := 0; ; offset += pageSize {
		res, err := c.resource(ctx, path, true, offset)
		if err != nil {
			return nil, err
		}
		if res.Embedded == nil {
			return nil, fmt.Errorf("yandex disk api: %q is not a folder", path)
		}
		items = append(items, res.Embedded.Items...)
		if res.Embedded.Offset+len(res.Embedded.Items) >= res.Embedded.Total {
			return items, nil
		}
	}
}

// ListAll returns every file under path, recursing into subfolders.
func (c *Client) ListAll(ctx context.Context, path string) ([]*Resource, error) {
	var files []*Resource
	if err := c.walk(ctx, path, &files); err != nil {
		return nil, err
	}
	return files, nil
}

func (c *Client) walk(ctx context.Context, path string, files *[]*Resource) error {
	items, err := c.ListChildren(ctx, path)
	if err != nil {
		return err
	}
	for _, it := range items {
		if it.Type == "dir" {
			if err := c.walk(ctx, it.Path, files); err != nil {
				return err
			}
			continue
		}
		*files = append(*files, it)
	}
	return nil
}

func (c *Client) resource(ctx context.Context, path string, list bool, offset int) (*Resource, error) {
	var out Resource
	q := url.Values{}
	q.Set("path", path)
	if list {
		q.Set("limit", "100")
		if offset > 0 {
			q.Set("offset", fmt.Sprintf("%d", offset))
		}
	}
	if err := c.get(ctx, "/resources?"+q.Encode(), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) get(ctx context.Context, path string, out interface{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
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

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("yandex disk api: %s: %s", resp.Status, string(body))
	}
	return json.Unmarshal(body, out)
}

func (c *Client) authorize(req *http.Request) error {
	token, err := c.token()
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "OAuth "+token)
	return nil
}
