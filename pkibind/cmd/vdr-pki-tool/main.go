// Command vdr-pki-tool makes keys, certificate requests and self-signed
// certificates on your own machine. Nothing is sent anywhere: the private key
// stays in the file it writes (mode 600, PKCS#8 PEM).
//
//	vdr-pki-tool self-signed --alg ML-DSA-65 --cn web.example.com --dns web.example.com [--ip 10.0.0.5] [--days 365] [--ca] --out web
//	vdr-pki-tool csr --alg ML-DSA-65 --cn web.example.com --dns web.example.com [--ip …] [--email …] [--uri …] --out web
//
// It writes <out>.key and <out>.crt (self-signed) or <out>.csr (request).
// Algorithms: ML-DSA-44, ML-DSA-65, ML-DSA-87, ECDSA-P256, ECDSA-P384,
// RSA-2048, RSA-3072, RSA-4096. A CSR goes to IssuePKICertificate, EST,
// ACME (certbot --csr) or the console's issue form.
package main

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"math/big"
	"net"
	"net/url"
	"os"
	"strings"
	"time"
)

type list []string

func (l *list) String() string     { return strings.Join(*l, ",") }
func (l *list) Set(v string) error { *l = append(*l, strings.Split(v, ",")...); return nil }

func newKey(alg string) (crypto.Signer, error) {
	switch strings.ToUpper(alg) {
	case "ML-DSA-44":
		return mldsa.GenerateKey(mldsa.MLDSA44())
	case "ML-DSA-65":
		return mldsa.GenerateKey(mldsa.MLDSA65())
	case "ML-DSA-87":
		return mldsa.GenerateKey(mldsa.MLDSA87())
	case "ECDSA-P256":
		return ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	case "ECDSA-P384":
		return ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	case "RSA-2048":
		return rsa.GenerateKey(rand.Reader, 2048)
	case "RSA-3072":
		return rsa.GenerateKey(rand.Reader, 3072)
	case "RSA-4096":
		return rsa.GenerateKey(rand.Reader, 4096)
	}
	return nil, fmt.Errorf("unknown algorithm %q (ML-DSA-44, ML-DSA-65, ML-DSA-87, ECDSA-P256, ECDSA-P384, RSA-2048, RSA-3072, RSA-4096)", alg)
}

func write(path, typ string, der []byte, mode os.FileMode) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s exists: choose another --out", path)
	}
	return os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: der}), mode)
}

func main() {
	if len(os.Args) < 2 || (os.Args[1] != "self-signed" && os.Args[1] != "csr") {
		fmt.Fprintln(os.Stderr, "usage: vdr-pki-tool self-signed|csr --alg ALG --cn NAME [--dns …] [--ip …] [--email …] [--uri …] [--days N] [--ca] --out PREFIX")
		os.Exit(2)
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	alg := fs.String("alg", "ML-DSA-65", "key algorithm")
	cn := fs.String("cn", "", "common name")
	out := fs.String("out", "", "file prefix: <out>.key and <out>.crt or <out>.csr")
	days := fs.Int("days", 365, "lifetime of a self-signed certificate (1 to 7300)")
	isCA := fs.Bool("ca", false, "self-signed CA certificate (may sign others)")
	var dns, ips, emails, uris list
	fs.Var(&dns, "dns", "DNS name (repeat or comma list)")
	fs.Var(&ips, "ip", "IP address")
	fs.Var(&emails, "email", "e-mail address")
	fs.Var(&uris, "uri", "URI")
	fs.Parse(os.Args[2:])
	if err := run(cmd, *alg, *cn, *out, *days, *isCA, dns, ips, emails, uris); err != nil {
		fmt.Fprintln(os.Stderr, "vdr-pki-tool:", err)
		os.Exit(1)
	}
}

func run(cmd, alg, cn, out string, days int, isCA bool, dns, ips, emails, uris []string) error {
	if out == "" {
		return errors.New("--out is required")
	}
	if cn == "" && len(dns)+len(ips)+len(emails)+len(uris) == 0 {
		return errors.New("give --cn or at least one --dns, --ip, --email or --uri")
	}
	var ipList []net.IP
	for _, s := range ips {
		ip := net.ParseIP(strings.TrimSpace(s))
		if ip == nil {
			return fmt.Errorf("bad IP %q", s)
		}
		ipList = append(ipList, ip)
	}
	var uriList []*url.URL
	for _, s := range uris {
		u, err := url.Parse(strings.TrimSpace(s))
		if err != nil || u.Scheme == "" {
			return fmt.Errorf("bad URI %q", s)
		}
		uriList = append(uriList, u)
	}
	key, err := newKey(alg)
	if err != nil {
		return err
	}
	kd, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return err
	}
	subj := pkix.Name{CommonName: cn}
	var der []byte
	var name, typ string
	if cmd == "csr" {
		der, err = x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{Subject: subj, DNSNames: dns, IPAddresses: ipList, EmailAddresses: emails, URIs: uriList}, key)
		name, typ = out+".csr", "CERTIFICATE REQUEST"
	} else {
		if days < 1 || days > 7300 {
			return errors.New("--days: 1 to 7300")
		}
		sn := make([]byte, 16)
		rand.Read(sn)
		sn[0] &= 0x7f
		now := time.Now().UTC().Truncate(time.Second)
		t := &x509.Certificate{SerialNumber: new(big.Int).SetBytes(sn), Subject: subj, DNSNames: dns, IPAddresses: ipList, EmailAddresses: emails, URIs: uriList,
			NotBefore: now.Add(-5 * time.Minute), NotAfter: now.AddDate(0, 0, days), BasicConstraintsValid: true}
		if isCA {
			t.IsCA, t.KeyUsage = true, x509.KeyUsageCertSign|x509.KeyUsageCRLSign|x509.KeyUsageDigitalSignature
		} else {
			t.KeyUsage = x509.KeyUsageDigitalSignature
			if _, ok := key.(*rsa.PrivateKey); ok {
				t.KeyUsage |= x509.KeyUsageKeyEncipherment
			}
			t.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}
		}
		der, err = x509.CreateCertificate(rand.Reader, t, t, key.Public(), key)
		name, typ = out+".crt", "CERTIFICATE"
	}
	if err != nil {
		return err
	}
	if err := write(out+".key", "PRIVATE KEY", kd, 0o600); err != nil {
		return err
	}
	if err := write(name, typ, der, 0o644); err != nil {
		os.Remove(out + ".key")
		return err
	}
	fmt.Printf("%s: %s, %s\n%s: private key (mode 600; it stays here)\n", name, strings.ToUpper(alg), typ, out+".key")
	return nil
}
