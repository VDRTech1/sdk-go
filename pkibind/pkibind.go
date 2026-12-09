// Package pkibind keeps a service's certificates from a vdr-pki binding
// (VDR Tech PKI, docs: vdrtech.ai/docs/api-pki/). The binding (made with
// CreatePKIBinding) fixes the names, the purpose and the chains; the service
// holds its token. The Manager makes a new key for each certificate, gets the
// certificates, renews them in their renewal window, writes them to a folder
// and serves them without a restart. With a dual binding it serves both
// chains on one listener: a client that supports ML-DSA gets the ML-DSA chain,
// the others the ECDSA chain.
package pkibind

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// DefaultEndpoint is the binding endpoint of VDR Tech.
const DefaultEndpoint = "https://pki.vdrtech.ai/bind/v1"

// State is the binding as the endpoint describes it.
type State struct {
	ID      string   `json:"id"`
	Service string   `json:"service"`
	CAID    string   `json:"ca_id"`
	Purpose string   `json:"purpose"`
	Chains  []string `json:"chains"`
	Names   struct {
		CN   string   `json:"cn"`
		DNS  []string `json:"dns"`
		IPs  []string `json:"ips"`
		URIs []string `json:"uris"`
	} `json:"names"`
}

// Manager keeps the certificates of one binding.
type Manager struct {
	Endpoint string       // DefaultEndpoint when empty
	Token    string       // the binding token
	Dir      string       // <chain>.key, <chain>.crt (certificate and intermediate), bundle.pem
	HTTP     *http.Client // http.DefaultClient when nil
	Now      func() time.Time
	// OnUpdate runs after new certificates are written (chains that changed).
	OnUpdate func(chains []string)

	mu     sync.RWMutex
	state  *State
	certs  map[string]*tls.Certificate
	bundle *x509.CertPool
}

func (m *Manager) now() time.Time {
	if m.Now != nil {
		return m.Now()
	}
	return time.Now()
}

func (m *Manager) call(ctx context.Context, method, path string, body any, out any) error {
	ep := m.Endpoint
	if ep == "" {
		ep = DefaultEndpoint
	}
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(ep, "/")+path, r)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+m.Token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "vdr-pki-bind")
	hc := m.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		var e struct{ Error string }
		json.Unmarshal(b, &e)
		if e.Error == "" {
			e.Error = strings.TrimSpace(string(b))
		}
		return fmt.Errorf("pkibind: %s %s: %d %s", method, path, resp.StatusCode, e.Error)
	}
	if s, ok := out.(*[]byte); ok {
		*s = b
		return nil
	}
	return json.Unmarshal(b, out)
}

func newKey(chain string) (crypto.Signer, error) {
	switch chain {
	case "pq":
		return mldsa.GenerateKey(mldsa.MLDSA65())
	case "classical":
		return ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	}
	return nil, fmt.Errorf("pkibind: unknown chain %q", chain)
}

func writeFile(path string, data []byte, mode os.FileMode) error {
	tmp := path + ".new"
	if err := os.WriteFile(tmp, data, mode); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// due reports whether the certificate in pair must be renewed now: missing,
// past two thirds of its life (the platform's window starts later for short
// lifetimes), or naming other names than the binding.
func (m *Manager) due(st *State, c *tls.Certificate) bool {
	if c == nil || c.Leaf == nil {
		return true
	}
	l := c.Leaf
	if m.now().After(l.NotBefore.Add(l.NotAfter.Sub(l.NotBefore) * 2 / 3)) {
		return true
	}
	return !sameNames(st, l)
}

func sameNames(st *State, l *x509.Certificate) bool {
	norm := func(x []string) string {
		c := append([]string{}, x...)
		sort.Strings(c)
		return strings.ToLower(strings.Join(c, ","))
	}
	var ips, uris []string
	for _, ip := range l.IPAddresses {
		ips = append(ips, ip.String())
	}
	for _, u := range l.URIs {
		uris = append(uris, u.String())
	}
	return norm(l.DNSNames) == norm(st.Names.DNS) && norm(ips) == norm(st.Names.IPs) && norm(uris) == norm(st.Names.URIs) &&
		strings.EqualFold(l.Subject.CommonName, st.Names.CN)
}

func (m *Manager) load(chain string) *tls.Certificate {
	c, err := tls.LoadX509KeyPair(filepath.Join(m.Dir, chain+".crt"), filepath.Join(m.Dir, chain+".key"))
	if err != nil {
		return nil
	}
	return &c
}

// Sync reads the binding, writes the trust bundle, and gets the certificates
// that are missing or due. It reports the chains that changed.
func (m *Manager) Sync(ctx context.Context) ([]string, error) {
	if m.Dir == "" || m.Token == "" {
		return nil, errors.New("pkibind: Dir and Token are required")
	}
	if err := os.MkdirAll(m.Dir, 0o700); err != nil {
		return nil, err
	}
	var st State
	if err := m.call(ctx, http.MethodGet, "/state", nil, &st); err != nil {
		return nil, err
	}
	var bundle []byte
	if err := m.call(ctx, http.MethodGet, "/bundle", nil, &bundle); err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(bundle) {
		return nil, errors.New("pkibind: empty trust bundle")
	}
	if err := writeFile(filepath.Join(m.Dir, "bundle.pem"), bundle, 0o644); err != nil {
		return nil, err
	}
	certs := map[string]*tls.Certificate{}
	csrs := map[string]string{}
	keys := map[string]crypto.Signer{}
	for _, ch := range st.Chains {
		c := m.load(ch)
		if !m.due(&st, c) {
			certs[ch] = c
			continue
		}
		k, err := newKey(ch)
		if err != nil {
			return nil, err
		}
		tpl := &x509.CertificateRequest{Subject: pkix.Name{CommonName: st.Names.CN}, DNSNames: st.Names.DNS}
		for _, ip := range st.Names.IPs {
			tpl.IPAddresses = append(tpl.IPAddresses, net.ParseIP(ip))
		}
		for _, u := range st.Names.URIs {
			if p, err := url.Parse(u); err == nil {
				tpl.URIs = append(tpl.URIs, p)
			}
		}
		der, err := x509.CreateCertificateRequest(rand.Reader, tpl, k)
		if err != nil {
			return nil, err
		}
		csrs[ch] = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: der}))
		keys[ch] = k
	}
	var changed []string
	if len(csrs) > 0 {
		var res struct {
			Certificates []struct {
				Chain    string `json:"chain"`
				ChainPEM string `json:"chain_pem"`
			} `json:"certificates"`
		}
		if err := m.call(ctx, http.MethodPost, "/issue", map[string]any{"csrs": csrs}, &res); err != nil {
			return nil, err
		}
		for _, c := range res.Certificates {
			k := keys[c.Chain]
			if k == nil {
				continue
			}
			kd, err := x509.MarshalPKCS8PrivateKey(k)
			if err != nil {
				return nil, err
			}
			kp := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: kd})
			if err := writeFile(filepath.Join(m.Dir, c.Chain+".key"), kp, 0o600); err != nil {
				return nil, err
			}
			if err := writeFile(filepath.Join(m.Dir, c.Chain+".crt"), []byte(c.ChainPEM), 0o644); err != nil {
				return nil, err
			}
			if lc := m.load(c.Chain); lc != nil {
				certs[c.Chain] = lc
				changed = append(changed, c.Chain)
			}
		}
	}
	m.mu.Lock()
	m.state, m.certs, m.bundle = &st, certs, pool
	m.mu.Unlock()
	if len(changed) > 0 && m.OnUpdate != nil {
		m.OnUpdate(changed)
	}
	return changed, nil
}

// Run syncs now and then every interval (default 1 hour) until ctx ends. On an
// error it tries again after 5 minutes and keeps serving what it has.
func (m *Manager) Run(ctx context.Context, interval time.Duration, onErr func(error)) {
	if interval <= 0 {
		interval = time.Hour
	}
	for {
		wait := interval
		if _, err := m.Sync(ctx); err != nil {
			if onErr != nil {
				onErr(err)
			}
			wait = 5 * time.Minute
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

// Certificates is the current certificates: ML-DSA first.
func (m *Manager) Certificates() []tls.Certificate {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []tls.Certificate
	for _, ch := range []string{"pq", "classical"} {
		if c := m.certs[ch]; c != nil {
			out = append(out, *c)
		}
	}
	return out
}

// Bundle is the trust bundle (the binding's roots), for checking peers.
func (m *Manager) Bundle() *x509.CertPool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.bundle
}

// TLSConfig serves the current certificates (renewed ones at once). With both
// chains, the handshake picks the ML-DSA chain for clients that support it.
func (m *Manager) TLSConfig() *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS12,
		GetConfigForClient: func(*tls.ClientHelloInfo) (*tls.Config, error) {
			cs := m.Certificates()
			if len(cs) == 0 {
				return nil, errors.New("pkibind: no certificate yet")
			}
			return &tls.Config{MinVersion: tls.VersionTLS12, Certificates: cs}, nil
		}}
}
