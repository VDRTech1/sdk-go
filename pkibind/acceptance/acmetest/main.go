// Command vdr-pki-acmetest is the live ACME test of vdr-pki (VACP #23): EAB account,
// http-01 to an unreachable name, a name outside the scope, dns-01 through a TXT
// hook, an ML-DSA certificate, ARI and revocation. The binding key comes in EAB_KEY.
//
//	EAB_KEY=... vdr-pki-acmetest <directory> <kid> <name> <txt hook>
package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"golang.org/x/crypto/acme"
)

func step(f string, a ...any) {
	fmt.Printf("%s  "+f+"\n", append([]any{time.Now().UTC().Format("15:04:05")}, a...)...)
}
func die(err error) { fmt.Println("FAIL", err); os.Exit(1) }

func main() {
	dir, kid, keyB64, name, hook := os.Args[1], os.Args[2], os.Getenv("EAB_KEY"), os.Args[3], os.Args[4]
	ctx := context.Background()
	hk, err := base64.RawURLEncoding.DecodeString(keyB64)
	if err != nil {
		die(err)
	}
	ak, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	cl := &acme.Client{Key: ak, DirectoryURL: dir, UserAgent: "vdr-pki-live-test"}
	t0 := time.Now()
	a, err := cl.Register(ctx, &acme.Account{ExternalAccountBinding: &acme.ExternalAccountBinding{KID: kid, Key: hk}}, acme.AcceptTOS)
	if err != nil {
		die(err)
	}
	step("PASS account %s (%s)", a.Status, a.URI[strings.LastIndex(a.URI, "/")+1:])
	// 1. http-01 to a name nothing serves: invalid, with the CA server's reason.
	o, err := cl.AuthorizeOrder(ctx, acme.DomainIDs("nohost."+name))
	if err != nil {
		die(err)
	}
	z, _ := cl.GetAuthorization(ctx, o.AuthzURLs[0])
	for _, c := range z.Challenges {
		if c.Type == "http-01" {
			r, err := cl.Accept(ctx, c)
			if err == nil && r.Status == "invalid" && r.Error != nil {
				step("PASS http-01 to an unreachable name is invalid: %s", r.Error)
			} else {
				step("FAIL http-01 unreachable: %v %v", err, r)
			}
		}
	}
	// 2. Outside the scope.
	if _, err := cl.AuthorizeOrder(ctx, acme.DomainIDs("www.vdrtech.net")); err != nil && strings.Contains(err.Error(), "rejectedIdentifier") {
		step("PASS outside the scope refused at the order")
	} else {
		step("FAIL scope: %v", err)
	}
	// 3. dns-01 with a public TXT record: valid.
	o, err = cl.AuthorizeOrder(ctx, acme.DomainIDs(name))
	if err != nil {
		die(err)
	}
	z, _ = cl.GetAuthorization(ctx, o.AuthzURLs[0])
	var dc *acme.Challenge
	for _, c := range z.Challenges {
		if c.Type == "dns-01" {
			dc = c
		}
	}
	rec, _ := cl.DNS01ChallengeRecord(dc.Token)
	if out, err := exec.Command(hook, "set", "_acme-challenge."+name, rec).CombinedOutput(); err != nil {
		die(fmt.Errorf("hook: %v %s", err, out))
	}
	step("TXT _acme-challenge.%s set; waiting 30 s for DNS", name)
	time.Sleep(30 * time.Second)
	var r *acme.Challenge
	for i := 0; i < 4; i++ {
		r, err = cl.Accept(ctx, dc)
		if err == nil && r.Status == "valid" {
			break
		}
		if r != nil && r.Status == "invalid" {
			break
		}
		time.Sleep(15 * time.Second)
	}
	if err != nil || r.Status != "valid" {
		step("FAIL dns-01: %v %+v", err, r)
		exec.Command(hook, "delete", "_acme-challenge."+name, "").Run()
		os.Exit(1)
	}
	step("PASS dns-01 validated by the CA server")
	o, err = cl.WaitOrder(ctx, o.URI)
	if err != nil {
		die(err)
	}
	ck, _ := mldsa.GenerateKey(mldsa.MLDSA65())
	csr, _ := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{Subject: pkix.Name{CommonName: name}, DNSNames: []string{name}}, ck)
	ders, curl, err := cl.CreateOrderCert(ctx, o.FinalizeURL, csr, true)
	if err != nil {
		die(err)
	}
	leaf, _ := x509.ParseCertificate(ders[0])
	step("PASS certificate %x, %d certificates in the chain, key %s, not after %s", leaf.SerialNumber, len(ders), leaf.PublicKeyAlgorithm, leaf.NotAfter.Format("2006-01-02"))
	os.WriteFile("acme-leaf.der", ders[0], 0600)
	os.WriteFile("acme-inter.der", ders[1], 0600)
	_ = curl
	// 4. ARI.
	sn, _ := asn1Serial(leaf)
	id := base64.RawURLEncoding.EncodeToString(leaf.AuthorityKeyId) + "." + base64.RawURLEncoding.EncodeToString(sn)
	resp, err := http.Get(strings.Replace(dir, "/directory", "/renewal-info/"+id, 1))
	if err == nil && resp.StatusCode == 200 {
		var v map[string]map[string]string
		json.NewDecoder(resp.Body).Decode(&v)
		step("PASS ARI window %s to %s", v["suggestedWindow"]["start"], v["suggestedWindow"]["end"])
	} else {
		step("FAIL ARI %v", err)
	}
	// 5. Revoke through ACME.
	if err := cl.RevokeCert(ctx, nil, ders[0], acme.CRLReasonCessationOfOperation); err != nil {
		step("FAIL revoke %v", err)
	} else {
		step("PASS revoked through ACME")
	}
	exec.Command(hook, "delete", "_acme-challenge."+name, "").Run()
	step("time %s", time.Since(t0).Round(time.Second))
}

func asn1Serial(c *x509.Certificate) ([]byte, error) {
	b := c.SerialNumber.Bytes()
	if len(b) > 0 && b[0]&0x80 != 0 {
		b = append([]byte{0}, b...)
	}
	return b, nil
}
