// Package vdr is the Go SDK of the VDR Tech API (https://vdrtech.ai/docs/api/).
//
//	c, err := vdr.New()                       // credentials from the environment or ~/.vdr/credentials
//	out, err := c.Compute.ListInstances(ctx, &vdr.ListInstancesInput{})
//
// Each service is a field of Client (c.Compute, c.Iam, c.Resources, …). The
// service files (zz_*.go) are generated from the API model; do not edit them.
package vdr

import (
	"bufio"
	"bytes"
	"context"
	crand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// Version is the SDK's version (in the User-Agent).
const Version = "0.25.0"

// DefaultEndpoint is the API's address.
const DefaultEndpoint = "https://api.vdrtech.ai"

// Credentials sign or carry each request: an access key (ID and secret), or
// an API token. An access key is used when both are set.
type Credentials struct {
	AccessKeyID     string
	SecretAccessKey string
	Token           string
}

// Client calls the API. Make it with New; it is safe for concurrent use.
type Client struct {
	services
	Endpoint    string
	Credentials Credentials
	HTTP        *http.Client
	UserAgent   string
	MaxRetries  int // calls that fail with 429, 502, 503 or 504 are tried again (default 3)
	now         func() time.Time
}

// Option changes a new Client.
type Option func(*Client)

// WithCredentials sets the credentials (instead of the environment and the file).
func WithCredentials(c Credentials) Option { return func(cl *Client) { cl.Credentials = c } }

// WithProfile reads the credentials of a profile in ~/.vdr/credentials.
func WithProfile(name string) Option {
	return func(cl *Client) {
		if c, err := LoadProfile(name); err == nil {
			cl.Credentials = c
		}
	}
}

// WithEndpoint sets the API's address.
func WithEndpoint(u string) Option {
	return func(cl *Client) { cl.Endpoint = strings.TrimRight(u, "/") }
}

// WithHTTPClient sets the HTTP client.
func WithHTTPClient(h *http.Client) Option { return func(cl *Client) { cl.HTTP = h } }

// New makes a Client. Credentials come from, in order: the options;
// VDR_ACCESS_KEY_ID and VDR_SECRET_ACCESS_KEY; VDR_TOKEN; the profile
// VDR_PROFILE (default "default") in ~/.vdr/credentials.
func New(opts ...Option) (*Client, error) {
	c := &Client{Endpoint: DefaultEndpoint, HTTP: &http.Client{Timeout: 90 * time.Second}, MaxRetries: 3, now: time.Now,
		UserAgent: "vdr-sdk-go/" + Version}
	if e := os.Getenv("VDR_ENDPOINT"); e != "" {
		c.Endpoint = strings.TrimRight(e, "/")
	}
	switch {
	case os.Getenv("VDR_ACCESS_KEY_ID") != "":
		c.Credentials = Credentials{AccessKeyID: os.Getenv("VDR_ACCESS_KEY_ID"), SecretAccessKey: os.Getenv("VDR_SECRET_ACCESS_KEY")}
	case os.Getenv("VDR_TOKEN") != "":
		c.Credentials = Credentials{Token: os.Getenv("VDR_TOKEN")}
	default:
		p := os.Getenv("VDR_PROFILE")
		if p == "" {
			p = "default"
		}
		c.Credentials, _ = LoadProfile(p)
	}
	for _, o := range opts {
		o(c)
	}
	if c.Credentials.AccessKeyID == "" && c.Credentials.Token == "" {
		return nil, errors.New("vdr: no credentials: set VDR_ACCESS_KEY_ID and VDR_SECRET_ACCESS_KEY, or run: vdr configure")
	}
	c.init()
	return c, nil
}

// CredentialsFile is ~/.vdr/credentials (VDR_CREDENTIALS_FILE overrides).
func CredentialsFile() string {
	if f := os.Getenv("VDR_CREDENTIALS_FILE"); f != "" {
		return f
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".vdr", "credentials")
}

// LoadProfile reads a profile from the credentials file (INI form):
//
//	[default]
//	access_key_id = VDRK…
//	secret_access_key = …
func LoadProfile(name string) (Credentials, error) {
	var c Credentials
	f, err := os.Open(CredentialsFile())
	if err != nil {
		return c, err
	}
	defer f.Close()
	cur := ""
	found := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if l == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, ";") {
			continue
		}
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") {
			cur = strings.TrimSpace(l[1 : len(l)-1])
			continue
		}
		if cur != name {
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !ok {
			continue
		}
		found = true
		switch strings.TrimSpace(k) {
		case "access_key_id":
			c.AccessKeyID = strings.TrimSpace(v)
		case "secret_access_key":
			c.SecretAccessKey = strings.TrimSpace(v)
		case "token":
			c.Token = strings.TrimSpace(v)
		}
	}
	if !found {
		return c, fmt.Errorf("vdr: no profile %q in %s", name, CredentialsFile())
	}
	return c, sc.Err()
}

// Error is an answer with an error status.
type Error struct {
	Status    int
	Code      string // unauthenticated, forbidden, not_found, refused, bad_request, throttled, internal, unavailable
	Message   string
	RequestID string
}

func (e *Error) Error() string {
	return fmt.Sprintf("vdr: %s (%d %s, request %s)", e.Message, e.Status, e.Code, e.RequestID)
}

// IsNotFound reports whether err is a not_found answer.
func IsNotFound(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == "not_found"
}

// call makes one API call: in's path and query fields go into the URL, the
// other fields into a JSON body; the answer goes into out (nil: none).
func (c *Client) call(ctx context.Context, method, path string, in any, out any) error {
	query := url.Values{}
	var body []byte
	if in != nil {
		v := reflect.ValueOf(in)
		for v.Kind() == reflect.Pointer {
			if v.IsNil() {
				break
			}
			v = v.Elem()
		}
		if v.Kind() == reflect.Struct {
			t := v.Type()
			hasBody := false
			for i := 0; i < t.NumField(); i++ {
				f, fv := t.Field(i), v.Field(i)
				if p := f.Tag.Get("path"); p != "" {
					s := fmt.Sprint(fv.Interface())
					if s == "" {
						return fmt.Errorf("vdr: %s is required", p)
					}
					path = strings.ReplaceAll(path, "{"+p+"}", url.PathEscape(s))
				} else if q := f.Tag.Get("query"); q != "" {
					if !fv.IsZero() {
						query.Set(q, fmt.Sprint(fv.Interface()))
					}
				} else if f.Tag.Get("json") != "-" {
					hasBody = true
				}
			}
			if hasBody && (method == "POST" || method == "PUT" || method == "PATCH") {
				var err error
				if body, err = json.Marshal(in); err != nil {
					return err
				}
			}
		}
	}
	if (method == "POST" || method == "PUT" || method == "PATCH") && body == nil {
		body = []byte("{}")
	}
	return c.Raw(ctx, method, path, query, body, out)
}

// Raw makes a call with a ready path, query and body (the CLI uses it).
func (c *Client) Raw(ctx context.Context, method, path string, query url.Values, body []byte, out any) error {
	u := c.Endpoint + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	// One idempotency key for every try of a POST: a retry is never done twice.
	idem := ""
	if method == http.MethodPost {
		b := make([]byte, 16)
		crand.Read(b)
		idem = hex.EncodeToString(b)
	}
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, u, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", c.UserAgent)
		req.Header.Set("Accept", "application/json")
		if idem != "" {
			req.Header.Set("X-Vdr-Idempotency-Key", idem)
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if c.Credentials.AccessKeyID != "" {
			Sign(req, body, c.Credentials.AccessKeyID, c.Credentials.SecretAccessKey, c.now())
		} else {
			req.Header.Set("Authorization", "Bearer "+c.Credentials.Token)
		}
		resp, err := c.HTTP.Do(req)
		if err != nil {
			if attempt < c.MaxRetries && ctx.Err() == nil {
				if sleep(ctx, attempt) {
					continue
				}
			}
			return err
		}
		b, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
		resp.Body.Close()
		if err != nil {
			return err
		}
		if resp.StatusCode >= 300 {
			e := &Error{Status: resp.StatusCode, RequestID: resp.Header.Get("X-Vdr-Request-Id")}
			var w struct {
				Error struct{ Code, Message string } `json:"error"`
			}
			if json.Unmarshal(b, &w) == nil && w.Error.Code != "" {
				e.Code, e.Message = w.Error.Code, w.Error.Message
			} else {
				e.Code, e.Message = "http_"+strconv.Itoa(resp.StatusCode), strings.TrimSpace(string(b))
			}
			retry := resp.StatusCode == 429 || resp.StatusCode == 502 || resp.StatusCode == 503 || resp.StatusCode == 504
			if retry && attempt < c.MaxRetries && sleep(ctx, attempt) {
				continue
			}
			return e
		}
		if out == nil || len(b) == 0 {
			return nil
		}
		if raw, ok := out.(*json.RawMessage); ok {
			*raw = append((*raw)[:0], b...)
			return nil
		}
		return json.Unmarshal(b, out)
	}
}

// sleep waits before a retry: 0.5 s, 1 s, 2 s … with jitter. false: ctx ended.
func sleep(ctx context.Context, attempt int) bool {
	d := time.Duration(500<<attempt)*time.Millisecond + time.Duration(rand.IntN(250))*time.Millisecond
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
