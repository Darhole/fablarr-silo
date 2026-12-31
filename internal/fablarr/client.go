// Package fablarr talks to Fablarr's request API, described in API.md.
package fablarr

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const maxAnswer = 2 << 20 // 2 MiB

// Client holds Fablarr's address and the request key.
type Client struct {
	address string
	key     string
	http    *http.Client
}

// Person is whoever is asking, as Silo knows them.
type Person struct {
	ID    string
	Name  string
	Admin bool
}

// Refusal is an answer from Fablarr that says no, with a sentence the person can read.
type Refusal struct {
	Status  int
	Message string
}

func (r *Refusal) Error() string { return fmt.Sprintf("Fablarr answered %d: %s", r.Status, r.Message) }

func New(address, key string) (*Client, error) {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return nil, errors.New("The address should look like http://fablarr:8787")
	}
	if key = strings.TrimSpace(key); key == "" {
		return nil, errors.New("The request key is missing")
	}
	return &Client{
		address: u.Scheme + "://" + u.Host + strings.TrimRight(u.Path, "/") + "/api/requests/v1",
		key:     key,
		http: &http.Client{
			Timeout: 8 * time.Second, // Silo gives up on the plugin after 10.
			// Following a redirect could hand the key to another server.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

// Check makes sure that Fablarr is there and accepts the key.
func (c *Client) Check(ctx context.Context) error {
	answer, err := c.call(ctx, nil, "GET", "/check", nil)
	if err != nil {
		return err
	}
	var about struct {
		App     string `json:"app"`
		Version int    `json:"version"`
	}
	if json.Unmarshal(answer, &about) != nil || about.App != "Fablarr" || about.Version != 1 {
		return errors.New("something answered, but it isn't a version of Fablarr this plugin knows")
	}
	return nil
}

func (c *Client) Find(ctx context.Context, p Person, query string) (json.RawMessage, error) {
	return c.call(ctx, &p, "GET", "/find?"+url.Values{"q": {query}}.Encode(), nil)
}

func (c *Client) Requests(ctx context.Context, p Person) (json.RawMessage, error) {
	return c.call(ctx, &p, "GET", "/requests", nil)
}

func (c *Client) Ask(ctx context.Context, p Person, bookID, kind string) (json.RawMessage, error) {
	return c.call(ctx, &p, "POST", "/requests", map[string]string{"bookId": bookID, "kind": kind})
}

func (c *Client) Withdraw(ctx context.Context, p Person, id uint64) (json.RawMessage, error) {
	return c.call(ctx, &p, "DELETE", "/requests/"+strconv.FormatUint(id, 10), nil)
}

func (c *Client) call(ctx context.Context, p *Person, method, path string, body any) (json.RawMessage, error) {
	var send io.Reader
	if body != nil {
		text, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		send = bytes.NewReader(text)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.address+path, send)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Api-Key", c.key)
	req.Header.Set("Content-Type", "application/json")
	if p != nil {
		req.Header.Set("X-Person-Id", p.ID)
		req.Header.Set("X-Person-Name", url.PathEscape(p.Name))
		req.Header.Set("X-Person-Admin", strconv.FormatBool(p.Admin))
	}

	res, err := c.http.Do(req)
	if err != nil {
		return nil, errors.New("couldn't reach Fablarr")
	}
	defer res.Body.Close()
	answer, err := io.ReadAll(io.LimitReader(res.Body, maxAnswer+1))
	if err != nil {
		return nil, errors.New("couldn't read Fablarr's answer")
	}
	if len(answer) > maxAnswer || !safeAnswer(answer, c.key) || res.StatusCode >= 500 {
		return nil, errors.New("Fablarr's answer wasn't usable")
	}
	if res.StatusCode != http.StatusOK {
		var no struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(answer, &no) // Without a sentence, the status has to do.
		return nil, &Refusal{Status: res.StatusCode, Message: no.Error}
	}
	return answer, nil
}

// Check decoded keys and values, including escaped strings and duplicate fields.
func safeAnswer(answer []byte, key string) bool {
	if !json.Valid(answer) || bytes.Contains(answer, []byte(key)) {
		return false
	}
	decoder := json.NewDecoder(bytes.NewReader(answer))
	decoder.UseNumber()
	for {
		token, err := decoder.Token()
		if err != nil {
			return err == io.EOF
		}
		if text, ok := token.(string); ok && strings.Contains(text, key) {
			return false
		}
	}
}
