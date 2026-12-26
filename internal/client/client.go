// Package client calls the Adatage Cloud API: ConnectRPC with JSON bodies over HTTP, signed in as a service account (see
// docs/access/service-accounts.md in the platform repository).
package client

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Adatage/terraform-provider-adatage/internal/api"
)

// DefaultAPI is where the APIs are: every domain has its own host.
const DefaultAPI = "https://{host}.api.cloud.adatage.com"

const grantType = "urn:ietf:params:oauth:grant-type:jwt-bearer"

type Credentials struct {
	Type             string `json:"type"`
	ServiceAccountID string `json:"service_account_id"`
	KeyID            string `json:"key_id"`
	PrivateKey       string `json:"private_key"`
	ProjectID        string `json:"project_id"`
	TokenURI         string `json:"token_uri"`
}

func ParseCredentials(text string) (*Credentials, error) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "{") {
		raw, err := os.ReadFile(text)
		if err != nil {
			return nil, fmt.Errorf("credentials: %w", err)
		}
		text = string(raw)
	}
	var c Credentials
	if err := json.Unmarshal([]byte(text), &c); err != nil {
		return nil, fmt.Errorf("credentials: %w", err)
	}
	if c.ServiceAccountID == "" || c.KeyID == "" || c.PrivateKey == "" {
		return nil, errors.New("credentials: service_account_id, key_id and private_key are required")
	}

	return &c, nil
}

type Error struct {
	Code    string
	Message string
	Status  int
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

func IsNotFound(err error) bool {
	var e *Error
	return errors.As(err, &e) && (e.Code == "not_found" || e.Status == http.StatusNotFound)
}

// Options say where the API is and who calls it.
type Options struct {
	// API is the address of the APIs: a template with {host}, which every API domain fills in (the default), or one address that serves
	// all of them.
	API         string
	Project     string
	Credentials *Credentials
	AccessToken string
	// TokenFile holds an access token that somebody else keeps fresh; it is read for every request. AccessToken and Credentials win.
	TokenFile string
	HTTP      *http.Client
	Agent     string
}

type Client struct {
	API     string
	Project string
	HTTP    *http.Client
	Agent   string

	creds     *Credentials
	tokenFile string
	mu        sync.Mutex
	token     string
	until     time.Time
}

func New(o Options) (*Client, error) {
	if o.API == "" {
		o.API = DefaultAPI
	}
	if o.Project == "" && o.Credentials != nil {
		o.Project = o.Credentials.ProjectID
	}
	if o.Project == "" {
		return nil, errors.New("a project is required")
	}
	if o.Credentials == nil && o.AccessToken == "" && o.TokenFile == "" {
		return nil, errors.New("credentials or an access token are required")
	}
	h := o.HTTP
	if h == nil {
		h = &http.Client{Timeout: 2 * time.Minute}
	}
	c := &Client{API: strings.TrimRight(o.API, "/"), Project: o.Project, HTTP: h, Agent: o.Agent, creds: o.Credentials, token: o.AccessToken}
	if o.Credentials == nil && o.AccessToken == "" {
		c.tokenFile = o.TokenFile
	}
	if o.AccessToken != "" {
		c.until = time.Now().Add(100 * 365 * 24 * time.Hour)
	}

	return c, nil
}

// endpoint is the address of a method of a domain.
func (c *Client) endpoint(host, path string) string {
	if strings.Contains(c.API, "{host}") {
		return strings.ReplaceAll(c.API, "{host}", host) + path
	}

	return c.API + path
}

func (c *Client) tokenURI() string {
	if c.creds != nil && c.creds.TokenURI != "" {
		return c.creds.TokenURI
	}

	return c.endpoint("iam", "/oauth2/token")
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// assertion is the signed JWT that is exchanged for an access token (RFC 7523): the key id as kid, the service account as iss and sub,
// and the token endpoint as aud.
func (c *Client) assertion() (string, error) {
	block, _ := pem.Decode([]byte(c.creds.PrivateKey))
	if block == nil {
		return "", errors.New("credentials: private_key is not PEM")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return "", fmt.Errorf("credentials: %w", err)
	}
	key, ok := parsed.(ed25519.PrivateKey)
	if !ok {
		return "", errors.New("credentials: private_key is not an Ed25519 key")
	}
	jti := make([]byte, 16)
	if _, err := rand.Read(jti); err != nil {
		return "", err
	}
	now := time.Now()
	h, _ := json.Marshal(map[string]string{"alg": "EdDSA", "typ": "JWT", "kid": c.creds.KeyID})
	cl, _ := json.Marshal(map[string]any{"iss": c.creds.ServiceAccountID, "sub": c.creds.ServiceAccountID, "aud": c.tokenURI(), "iat": now.Unix(), "exp": now.Add(10 * time.Minute).Unix(), "jti": b64(jti)})
	signing := b64(h) + "." + b64(cl)

	return signing + "." + b64(ed25519.Sign(key, []byte(signing))), nil
}

func (c *Client) bearer(ctx context.Context) (string, error) {
	if c.tokenFile != "" {
		raw, err := os.ReadFile(c.tokenFile)
		if err != nil {
			return "", fmt.Errorf("read the access token file: %w", err)
		}
		token := strings.TrimSpace(string(raw))
		if token == "" {
			return "", errors.New("the access token file is empty")
		}

		return token, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" && time.Now().Before(c.until) {
		return c.token, nil
	}
	if c.creds == nil {
		return "", errors.New("the access token has expired")
	}
	a, err := c.assertion()
	if err != nil {
		return "", err
	}
	form := url.Values{"grant_type": {grantType}, "assertion": {a}}
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.tokenURI(), strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if c.Agent != "" {
		req.Header.Set("User-Agent", c.Agent)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("signing in: %w", err)
	}
	data, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	res.Body.Close()
	_ = json.Unmarshal(data, &out)
	if res.StatusCode != http.StatusOK || out.AccessToken == "" {
		msg := strings.TrimSpace(string(data))
		if out.Error != "" {
			msg = out.Error + ": " + out.Description
		}

		return "", fmt.Errorf("signing in: %s (%d)", msg, res.StatusCode)
	}
	secs := out.ExpiresIn
	if secs <= 0 {
		secs = 3600
	}
	c.token = out.AccessToken
	c.until = time.Now().Add(time.Duration(secs)*time.Second - 5*time.Minute)

	return c.token, nil
}

func (c *Client) post(ctx context.Context, url, token string, body []byte, out any) error {
	var last error
	for attempt := 0; attempt < 4; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * 2 * time.Second):
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Connect-Protocol-Version", "1")
		req.Header.Set("X-Project", c.Project)
		if c.Agent != "" {
			req.Header.Set("User-Agent", c.Agent)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := c.HTTP.Do(req)
		if err != nil {
			last = err
			continue
		}
		data, _ := io.ReadAll(io.LimitReader(res.Body, 32<<20))
		res.Body.Close()
		if res.StatusCode == http.StatusOK {
			if out == nil || len(bytes.TrimSpace(data)) == 0 {
				return nil
			}

			return json.Unmarshal(data, out)
		}
		e := &Error{Status: res.StatusCode, Code: strings.ToLower(strings.ReplaceAll(http.StatusText(res.StatusCode), " ", "_")), Message: strings.TrimSpace(string(data))}
		var ce struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}
		if json.Unmarshal(data, &ce) == nil && ce.Code != "" {
			e.Code, e.Message = ce.Code, ce.Message
		}
		if res.StatusCode == http.StatusBadGateway || res.StatusCode == http.StatusServiceUnavailable || res.StatusCode == http.StatusGatewayTimeout || e.Code == "unavailable" {
			last = e
			continue
		}

		return e
	}

	return last
}

// Call runs a unary method of a public API: service is the full name, such as cloud.compute.v1.InstanceService. The request is checked
// against the API's descriptors before it is sent, and the project is filled in when the method takes one and the body does not name a
// project or an organization.
func (c *Client) Call(ctx context.Context, service, method string, body map[string]any) (map[string]any, error) {
	m, err := api.Lookup(service, method)
	if err != nil {
		return nil, err
	}
	if body == nil {
		body = map[string]any{}
	}
	if m.HasField("project_id") {
		_, hasProject := body["projectId"]
		_, hasOrg := body["organizationId"]
		if !hasProject && !hasOrg {
			body["projectId"] = c.Project
		}
	}
	raw, err := m.Encode(body)
	if err != nil {
		return nil, err
	}
	token, err := c.bearer(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]any{}
	err = c.post(ctx, c.endpoint(m.Host, m.Path), token, raw, &out)

	return out, err
}

// Operation is what a method that changes something answers: the work may still be running.
type Operation struct {
	Name     string
	Target   string
	Done     bool
	Response map[string]any
}

func ParseOperation(m map[string]any) Operation {
	op := Operation{}
	op.Name, _ = m["name"].(string)
	op.Target, _ = m["target"].(string)
	op.Done, _ = m["done"].(bool)
	op.Response, _ = m["response"].(map[string]any)

	return op
}

func operationError(m map[string]any) error {
	e, ok := m["error"].(map[string]any)
	if !ok {
		return nil
	}
	code, _ := e["code"].(string)
	msg, _ := e["message"].(string)
	if msg == "" {
		msg = "the operation failed"
	}

	return fmt.Errorf("the operation failed: %s %s", code, msg)
}

// Wait polls the operation service of the domain until the operation is done, and returns it with the resource it made in Response.
func (c *Client) Wait(ctx context.Context, service string, first map[string]any) (Operation, error) {
	domain := api.Domain(service)
	op := ParseOperation(first)
	cur := first
	for {
		if op.Done {
			return op, operationError(cur)
		}
		if op.Name == "" {
			return op, errors.New("the API returned no operation")
		}
		select {
		case <-ctx.Done():
			return op, ctx.Err()
		case <-time.After(2 * time.Second):
		}
		var err error
		cur, err = c.Call(ctx, "cloud."+domain+".v1.OperationService", "GetOperation", map[string]any{"name": op.Name})
		if err != nil {
			return op, err
		}
		op = ParseOperation(cur)
	}
}

// Do calls a method that answers with an operation and waits for it.
func (c *Client) Do(ctx context.Context, service, method string, body map[string]any) (Operation, error) {
	res, err := c.Call(ctx, service, method, body)
	if err != nil {
		return Operation{}, err
	}

	return c.Wait(ctx, service, res)
}
