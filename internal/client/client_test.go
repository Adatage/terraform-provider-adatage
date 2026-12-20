package client

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func credentials(t *testing.T, tokenURI string) (*Credentials, ed25519.PublicKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}

	return &Credentials{Type: "service_account", ServiceAccountID: "5001", KeyID: "7001", ProjectID: "9001", TokenURI: tokenURI,
		PrivateKey: string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))}, pub
}

func segment(t *testing.T, s string, into any) {
	t.Helper()
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		t.Fatal(err)
	}
}

func TestSignInExchangesASignedAssertionForAToken(t *testing.T) {
	var pub ed25519.PublicKey
	var tokenURI string
	var exchanged, calls atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("POST /oauth2/token", func(w http.ResponseWriter, r *http.Request) {
		exchanged.Add(1)
		if ct := r.Header.Get("Content-Type"); ct != "application/x-www-form-urlencoded" {
			t.Errorf("the token endpoint takes a form, got %s", ct)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if g := r.PostForm.Get("grant_type"); g != "urn:ietf:params:oauth:grant-type:jwt-bearer" {
			t.Errorf("grant_type = %s", g)
		}
		parts := strings.Split(r.PostForm.Get("assertion"), ".")
		if len(parts) != 3 {
			t.Fatalf("the assertion is not a JWT: %q", r.PostForm.Get("assertion"))
		}
		var h struct{ Alg, Typ, Kid string }
		segment(t, parts[0], &h)
		var c struct {
			Iss, Sub, Aud, Jti string
			Iat, Exp           int64
		}
		segment(t, parts[1], &c)
		sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
		switch {
		case h.Alg != "EdDSA" || h.Kid != "7001":
			t.Errorf("header = %+v", h)
		case !ed25519.Verify(pub, []byte(parts[0]+"."+parts[1]), sig):
			t.Error("the signature does not verify with the public key")
		case c.Iss != "5001" || c.Sub != "5001":
			t.Errorf("iss and sub must be the service account: %+v", c)
		case c.Aud != tokenURI:
			t.Errorf("aud = %s, want %s", c.Aud, tokenURI)
		case c.Exp-c.Iat > 3600 || c.Exp <= c.Iat || c.Jti == "":
			t.Errorf("claims = %+v", c)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok-1", "token_type": "Bearer", "expires_in": 3600})
	})
	mux.HandleFunc("POST /cloud.compute.v1.SshKeyService/ListSshKeys", func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if a := r.Header.Get("Authorization"); a != "Bearer tok-1" {
			t.Errorf("Authorization = %q", a)
		}
		if p := r.Header.Get("X-Project"); p != "9001" {
			t.Errorf("X-Project = %q", p)
		}
		if v := r.Header.Get("Connect-Protocol-Version"); v != "1" {
			t.Errorf("Connect-Protocol-Version = %q", v)
		}
		body, _ := io.ReadAll(r.Body)
		var got map[string]any
		_ = json.Unmarshal(body, &got)
		if got["projectId"] != "9001" {
			t.Errorf("the project is not in the body: %s", body)
		}
		_, _ = w.Write([]byte(`{"sshKeys":[{"sshKeyId":"1","name":"admin"}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	tokenURI = srv.URL + "/oauth2/token"
	creds, p := credentials(t, tokenURI)
	pub = p
	c, err := New(Options{API: srv.URL, Credentials: creds})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		out, err := c.Call(context.Background(), "cloud.compute.v1.SshKeyService", "ListSshKeys", nil)
		if err != nil {
			t.Fatal(err)
		}
		if list, _ := out["sshKeys"].([]any); len(list) != 1 {
			t.Fatalf("answer = %v", out)
		}
	}
	if exchanged.Load() != 1 || calls.Load() != 2 {
		t.Errorf("the token is reused until it expires: %d exchanges, %d calls", exchanged.Load(), calls.Load())
	}
}

func TestEachDomainHasItsOwnHost(t *testing.T) {
	c, err := New(Options{Project: "1", AccessToken: "t"})
	if err != nil {
		t.Fatal(err)
	}
	for host, want := range map[string]string{
		"compute": "https://compute.api.cloud.adatage.com/cloud.compute.v1.InstanceService/GetInstance",
		"network": "https://network.api.cloud.adatage.com/cloud.compute.v1.InstanceService/GetInstance",
	} {
		if got := c.endpoint(host, "/cloud.compute.v1.InstanceService/GetInstance"); got != want {
			t.Errorf("%s: %s", host, got)
		}
	}
	if got := c.tokenURI(); got != "https://iam.api.cloud.adatage.com/oauth2/token" {
		t.Errorf("token uri = %s", got)
	}
}

func TestARequestTheAPIWouldNotUnderstandIsRefusedBeforeItIsSent(t *testing.T) {
	var sent atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { sent.Add(1) }))
	defer srv.Close()
	c, err := New(Options{API: srv.URL, Project: "1", AccessToken: "t"})
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		service, method string
		body            map[string]any
	}{
		"a field the message does not have":  {"cloud.compute.v1.InstanceService", "GetInstance", map[string]any{"instanceId": "1", "name": "x"}},
		"an enum name that does not exist":   {"cloud.network.v1.FirewallRuleService", "CreateFirewallRule", map[string]any{"firewallRule": map[string]any{"direction": "SIDEWAYS"}}},
		"a value of the wrong type":          {"cloud.compute.v1.InstanceService", "GetInstance", map[string]any{"instanceId": true}},
		"a method the service does not have": {"cloud.compute.v1.InstanceService", "LaunchInstance", map[string]any{}},
		"a service that does not exist":      {"cloud.compute.v1.ComputeService", "GetInstance", map[string]any{}},
	} {
		if _, err := c.Call(context.Background(), tc.service, tc.method, tc.body); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if sent.Load() != 0 {
		t.Errorf("%d invalid requests were sent", sent.Load())
	}
}

func TestAnOrganizationRequestDoesNotGetAProject(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	c, _ := New(Options{API: srv.URL, Project: "1", AccessToken: "t"})
	if _, err := c.Call(context.Background(), "cloud.iam.v1.RoleService", "CreateRole", map[string]any{"organizationId": "77", "slug": "x", "role": map[string]any{"name": "x"}}); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["projectId"]; ok || body["organizationId"] != "77" {
		t.Errorf("the role is of the organization, not of the project: %v", body)
	}
}

func TestWaitPollsTheDomainsOperationServiceUntilTheOperationIsDone(t *testing.T) {
	var polls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cloud.network.v1.OperationService/GetOperation" {
			t.Errorf("polled %s", r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(raw), `"name":"projects/1/operations/9"`) {
			t.Errorf("body = %s", raw)
		}
		if polls.Add(1) < 2 {
			_, _ = w.Write([]byte(`{"name":"projects/1/operations/9","target":"projects/1/networks/5"}`))

			return
		}
		_, _ = w.Write([]byte(`{"name":"projects/1/operations/9","target":"projects/1/networks/5","done":true,"response":{"@type":"type.googleapis.com/cloud.network.v1.Network","networkId":"5"}}`))
	}))
	defer srv.Close()
	c, _ := New(Options{API: srv.URL, Project: "1", AccessToken: "t"})
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	op, err := c.Wait(ctx, "cloud.network.v1.NetworkService", map[string]any{"name": "projects/1/operations/9", "target": "projects/1/networks/5"})
	if err != nil {
		t.Fatal(err)
	}
	if !op.Done || op.Response["networkId"] != "5" || polls.Load() != 2 {
		t.Errorf("op = %+v after %d polls", op, polls.Load())
	}
}

func TestAFailedOperationIsAnError(t *testing.T) {
	c, _ := New(Options{API: "http://unused", Project: "1", AccessToken: "t"})
	_, err := c.Wait(context.Background(), "cloud.compute.v1.InstanceService", map[string]any{"name": "o", "done": true, "error": map[string]any{"code": "failed_precondition", "message": "the project is not active"}})
	if err == nil || !strings.Contains(err.Error(), "the project is not active") {
		t.Errorf("err = %v", err)
	}
}

func TestErrorsKeepTheCodeOfTheAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":"not_found","message":"no such disk"}`))
	}))
	defer srv.Close()
	c, _ := New(Options{API: srv.URL, Project: "1", AccessToken: "t"})
	_, err := c.Call(context.Background(), "cloud.blockstorage.v1.DiskService", "GetDisk", map[string]any{"diskId": "1"})
	if !IsNotFound(err) || !strings.Contains(err.Error(), "no such disk") {
		t.Errorf("err = %v", err)
	}
}

func TestTheProjectComesFromTheCredentialsWhenNoneIsGiven(t *testing.T) {
	creds, _ := credentials(t, "https://iam.example/oauth2/token")
	creds.ProjectID = "77"
	c, err := New(Options{Credentials: creds})
	if err != nil {
		t.Fatal(err)
	}
	if c.Project != "77" {
		t.Errorf("project = %q, want the one of the credentials", c.Project)
	}
	if _, err := New(Options{AccessToken: "t"}); err == nil {
		t.Error("a client without a project is refused")
	}
}
