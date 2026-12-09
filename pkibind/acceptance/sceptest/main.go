// Command vdr-pki-sceptest is the live SCEP test of vdr-pki (VACP #23): it acts
// like an MDM device. GetCACaps, GetCACert, PKCSReq with an RSA key and the
// challenge (SCEP_CHALLENGE), a wrong challenge, and a RenewalReq signed by
// the issued certificate.
//
//	SCEP_CHALLENGE=... vdr-pki-sceptest <scep url>
package main

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/smallstep/scep"
	"github.com/smallstep/scep/x509util"
)

var fails int

func ok(f string, a ...any)  { fmt.Printf("PASS "+f+"\n", a...) }
func bad(f string, a ...any) { fmt.Printf("FAIL "+f+"\n", a...); fails++ }

func get(u string) ([]byte, string, error) {
	r, err := http.Get(u)
	if err != nil {
		return nil, "", err
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	if r.StatusCode != 200 {
		return nil, "", fmt.Errorf("%d %s", r.StatusCode, b)
	}
	return b, r.Header.Get("Content-Type"), nil
}

func op(u string, msg []byte) (*scep.PKIMessage, []byte, error) {
	r, err := http.Post(u+"?operation=PKIOperation", "application/x-pki-message", bytes.NewReader(msg))
	if err != nil {
		return nil, nil, err
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	if r.StatusCode != 200 {
		return nil, nil, fmt.Errorf("%d %s", r.StatusCode, b)
	}
	return nil, b, nil
}

func request(ra *x509.Certificate, typ scep.MessageType, key *rsa.PrivateKey, signer *x509.Certificate, cn, challenge string) []byte {
	der, err := x509util.CreateCertificateRequest(rand.Reader, &x509util.CertificateRequest{
		CertificateRequest: x509.CertificateRequest{Subject: pkix.Name{CommonName: cn}}, ChallengePassword: challenge}, key)
	if err != nil {
		panic(err)
	}
	csr, _ := x509.ParseCertificateRequest(der)
	m, err := scep.NewCSRRequest(csr, &scep.PKIMessage{MessageType: typ, Recipients: []*x509.Certificate{ra}, SignerKey: key, SignerCert: signer})
	if err != nil {
		panic(err)
	}
	return m.Raw
}

func main() {
	u, challenge := os.Args[1], os.Getenv("SCEP_CHALLENGE")
	t0 := time.Now()
	caps, _, err := get(u + "?operation=GetCACaps")
	if err == nil && strings.Contains(string(caps), "SCEPStandard") && strings.Contains(string(caps), "Renewal") {
		ok("GetCACaps: %s", strings.ReplaceAll(strings.TrimSpace(string(caps)), "\n", ", "))
	} else {
		bad("GetCACaps %v", err)
	}
	raw, ct, err := get(u + "?operation=GetCACert")
	if err != nil {
		bad("GetCACert %v", err)
		os.Exit(1)
	}
	certs, err := scep.CACerts(raw)
	if err != nil || len(certs) != 3 {
		bad("GetCACert: %v, %d certificates", err, len(certs))
		os.Exit(1)
	}
	ra, inter, root := certs[0], certs[1], certs[2]
	ok("GetCACert (%s): RA %q (RSA %d), %q, %q", ct, ra.Subject.CommonName, ra.PublicKey.(*rsa.PublicKey).N.BitLen(), inter.Subject.CommonName, root.Subject.CommonName)
	roots, inters := x509.NewCertPool(), x509.NewCertPool()
	roots.AddCert(root)
	inters.AddCert(inter)
	if _, err := ra.Verify(x509.VerifyOptions{Roots: roots, Intermediates: inters, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageAny}}); err != nil {
		bad("RA chain: %v", err)
	}
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "laptop-scep"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	sd, _ := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	self, _ := x509.ParseCertificate(sd)
	read := func(b []byte, signer *x509.Certificate) (*scep.PKIMessage, error) {
		m, err := scep.ParsePKIMessage(b, scep.WithCACerts([]*x509.Certificate{ra}))
		if err != nil {
			return nil, err
		}
		if m.CertRepMessage.PKIStatus == scep.SUCCESS {
			if err := m.DecryptPKIEnvelope(signer, key); err != nil {
				return nil, err
			}
		}
		return m, nil
	}
	// Wrong challenge.
	_, b, err := op(u, request(ra, scep.PKCSReq, key, self, "laptop-scep", "scep-nothing.wrong"))
	if m, err2 := read(b, self); err == nil && err2 == nil && m.CertRepMessage.PKIStatus == scep.FAILURE {
		ok("wrong challenge: FAILURE (failInfo %s)", m.CertRepMessage.FailInfo)
	} else {
		bad("wrong challenge: %v %v", err, err2)
	}
	// PKCSReq.
	_, b, err = op(u, request(ra, scep.PKCSReq, key, self, "laptop-scep", challenge))
	m, err2 := read(b, self)
	if err != nil || err2 != nil || m.CertRepMessage.PKIStatus != scep.SUCCESS {
		bad("PKCSReq: %v %v", err, err2)
		os.Exit(1)
	}
	c := m.CertRepMessage.Certificate
	if _, err := c.Verify(x509.VerifyOptions{Roots: roots, Intermediates: inters, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}); err != nil {
		bad("issued certificate chain: %v", err)
	} else {
		ok("PKCSReq: certificate %x for %q, RSA %d, client auth, verifies, not after %s", c.SerialNumber, c.Subject.CommonName, c.PublicKey.(*rsa.PublicKey).N.BitLen(), c.NotAfter.Format("2006-01-02"))
	}
	os.WriteFile("scep-leaf.der", c.Raw, 0600)
	// RenewalReq signed by the issued certificate (no challenge).
	_, b, err = op(u, request(ra, scep.RenewalReq, key, c, "laptop-scep", ""))
	m2, err2 := read(b, c)
	if err == nil && err2 == nil && m2.CertRepMessage.PKIStatus == scep.SUCCESS && m2.CertRepMessage.Certificate.SerialNumber.Cmp(c.SerialNumber) != 0 {
		ok("RenewalReq signed by the issued certificate: new certificate %x", m2.CertRepMessage.Certificate.SerialNumber)
	} else {
		bad("RenewalReq: %v %v", err, err2)
	}
	// RenewalReq signed by a self-signed certificate: refused.
	_, b, err = op(u, request(ra, scep.RenewalReq, key, self, "laptop-scep", ""))
	if m3, err2 := read(b, self); err == nil && err2 == nil && m3.CertRepMessage.PKIStatus == scep.FAILURE {
		ok("RenewalReq without a certificate of the CA: FAILURE (failInfo %s)", m3.CertRepMessage.FailInfo)
	} else {
		bad("renewal by a stranger: %v %v", err, err2)
	}
	fmt.Printf("time %s, fails %d\n", time.Since(t0).Round(time.Millisecond), fails)
	if fails > 0 {
		os.Exit(1)
	}
}
