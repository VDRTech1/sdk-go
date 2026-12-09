package pkibind

import (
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
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

type testCA struct {
	cert *x509.Certificate
	key  crypto.Signer
}

func newCA(t *testing.T, k crypto.Signer, cn string) testCA {
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: cn}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, k.Public(), k)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := x509.ParseCertificate(der)
	return testCA{c, k}
}

// fakeEndpoint is a binding endpoint with an ML-DSA and an ECDSA CA.
func fakeEndpoint(t *testing.T, issued *atomic.Int64) (*httptest.Server, map[string]testCA) {
	pk, _ := mldsa.GenerateKey(mldsa.MLDSA65())
	ek, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	cas := map[string]testCA{"pq": newCA(t, pk, "pq root"), "classical": newCA(t, ek, "classical root")}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /state", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer vdrb_test" {
			w.WriteHeader(401)
			w.Write([]byte(`{"error":"unknown binding"}`))
			return
		}
		w.Write([]byte(`{"id":"bnd-1","service":"custom:web","purpose":"server","chains":["pq","classical"],"names":{"cn":"web.corp.test","dns":["web.corp.test"],"ips":["127.0.0.1"]}}`))
	})
	mux.HandleFunc("GET /bundle", func(w http.ResponseWriter, r *http.Request) {
		for _, c := range cas {
			pem.Encode(w, &pem.Block{Type: "CERTIFICATE", Bytes: c.cert.Raw})
		}
	})
	mux.HandleFunc("POST /issue", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ CSRs map[string]string }
		json.NewDecoder(r.Body).Decode(&in)
		var out []map[string]string
		for ch, p := range in.CSRs {
			b, _ := pem.Decode([]byte(p))
			csr, err := x509.ParseCertificateRequest(b.Bytes)
			if err != nil || csr.CheckSignature() != nil {
				w.WriteHeader(400)
				return
			}
			n := issued.Add(1)
			tpl := &x509.Certificate{SerialNumber: big.NewInt(100 + n), Subject: csr.Subject, DNSNames: csr.DNSNames, IPAddresses: csr.IPAddresses,
				NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(90 * 24 * time.Hour), ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
			der, err := x509.CreateCertificate(rand.Reader, tpl, cas[ch].cert, csr.PublicKey, cas[ch].key)
			if err != nil {
				t.Error(err)
				return
			}
			out = append(out, map[string]string{"chain": ch, "chain_pem": string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))})
		}
		json.NewEncoder(w).Encode(map[string]any{"certificates": out})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, cas
}

func TestManager(t *testing.T) {
	var issued atomic.Int64
	srv, cas := fakeEndpoint(t, &issued)
	dir := t.TempDir()
	var updates [][]string
	now := time.Now()
	m := &Manager{Endpoint: srv.URL, Token: "vdrb_test", Dir: dir, Now: func() time.Time { return now },
		OnUpdate: func(c []string) { updates = append(updates, c) }}
	ctx := context.Background()
	ch, err := m.Sync(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(ch) != 2 || issued.Load() != 2 || len(updates) != 1 {
		t.Fatalf("first sync: %v, %d issued", ch, issued.Load())
	}
	if fi, _ := os.Stat(filepath.Join(dir, "pq.key")); fi.Mode().Perm() != 0o600 {
		t.Fatalf("key mode %v", fi.Mode())
	}
	if ch, _ := m.Sync(ctx); len(ch) != 0 || issued.Load() != 2 {
		t.Fatal("second sync issued again")
	}
	// One listener, two chains.
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() { tc := tls.Server(c, m.TLSConfig()); tc.Handshake(); tc.Close() }()
		}
	}()
	got := func(cfg *tls.Config) *x509.Certificate {
		c, err := tls.Dial("tcp", ln.Addr().String(), cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		return c.ConnectionState().PeerCertificates[0]
	}
	pool := m.Bundle()
	pq := got(&tls.Config{RootCAs: pool, ServerName: "web.corp.test"})
	cl := got(&tls.Config{RootCAs: pool, ServerName: "web.corp.test", MaxVersion: tls.VersionTLS12})
	if pq.CheckSignatureFrom(cas["pq"].cert) != nil || cl.CheckSignatureFrom(cas["classical"].cert) != nil {
		t.Fatal("chain selection")
	}
	// Renewal: past two thirds of the lifetime, new keys, served without a restart.
	now = now.Add(61 * 24 * time.Hour)
	if ch, err := m.Sync(ctx); err != nil || len(ch) != 2 || issued.Load() != 4 || len(updates) != 2 {
		t.Fatalf("renewal: %v %v %d", ch, err, issued.Load())
	}
	if pq2 := got(&tls.Config{RootCAs: pool, ServerName: "web.corp.test"}); pq2.SerialNumber.Cmp(pq.SerialNumber) == 0 {
		t.Fatal("the renewed certificate is not served")
	}
	// A bad token.
	bad := &Manager{Endpoint: srv.URL, Token: "vdrb_wrong", Dir: t.TempDir()}
	if _, err := bad.Sync(ctx); err == nil {
		t.Fatal("bad token accepted")
	}
}
