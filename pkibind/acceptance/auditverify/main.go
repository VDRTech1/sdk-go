// Command auditverify checks an exported vdr-pki audit log offline (JSON Lines,
// from GET /pki/audit.jsonl in the console or ListPKIAudit's "line" fields).
// It needs no key and no network. For each record:
//
//	hash = SHA-256( previous hash bytes || the line with "hash":"" )
//
// the first record's previous hash is 64 zeros, and seq grows by one.
//
// A ca.ceremony record (a CA made under two-person control) carries the
// ceremony statement and one signature for each new root. auditverify checks
// each signature with the root certificate in the record, the certificate's
// SHA-256 fingerprint, and that the statement names the record's CA.
//
//	auditverify pki-audit.jsonl
package main

import (
	"bufio"
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/mldsa"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: auditverify <file.jsonl>")
		os.Exit(2)
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	prev := strings.Repeat("0", 64)
	var seq int64
	n, ceremonies, signatures := 0, 0, 0
	for sc.Scan() {
		line := sc.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var r struct {
			Seq    int64           `json:"seq"`
			Action string          `json:"action"`
			Object string          `json:"object"`
			Detail json.RawMessage `json:"detail"`
			Prev   string          `json:"prev"`
			Hash   string          `json:"hash"`
		}
		if err := json.Unmarshal(line, &r); err != nil {
			fail(n+1, "not JSON: %v", err)
		}
		if r.Prev != prev {
			fail(n+1, "prev %s is not the hash before it (%s)", short(r.Prev), short(prev))
		}
		if n > 0 && r.Seq != seq+1 {
			fail(n+1, "seq %d after %d: a record is missing", r.Seq, seq)
		}
		blank := bytes.Replace(line, []byte(`"hash":"`+r.Hash+`"`), []byte(`"hash":""`), 1)
		pb, _ := hex.DecodeString(prev)
		sum := sha256.Sum256(append(pb, blank...))
		if hex.EncodeToString(sum[:]) != r.Hash {
			fail(n+1, "seq %d: the hash does not match the record", r.Seq)
		}
		if r.Action == "ca.ceremony" {
			k, err := ceremony(r.Object, r.Detail)
			if err != nil {
				fail(n+1, "seq %d: ceremony record: %v", r.Seq, err)
			}
			ceremonies++
			signatures += k
		}
		prev, seq = r.Hash, r.Seq
		n++
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fmt.Printf("OK: %d records, seq 1 to %d, last hash %s\n", n, seq, prev)
	if ceremonies > 0 {
		fmt.Printf("OK: %d ceremony records, %d root signatures verified\n", ceremonies, signatures)
	}
}

// ceremony checks a ca.ceremony record: each root signature over the statement.
func ceremony(object string, detail json.RawMessage) (int, error) {
	var d struct {
		Ceremony  string `json:"ceremony"`
		Statement string `json:"statement"`
		Sigs      []struct {
			Chain       string `json:"chain"`
			Fingerprint string `json:"sha256_fingerprint"`
			CertPEM     string `json:"cert_pem"`
			Signature   string `json:"signature"`
		} `json:"root_signatures"`
	}
	if err := json.Unmarshal(detail, &d); err != nil {
		return 0, err
	}
	var st struct {
		Ceremony string `json:"ceremony"`
		CA       string `json:"ca"`
	}
	if err := json.Unmarshal([]byte(d.Statement), &st); err != nil {
		return 0, fmt.Errorf("statement: %v", err)
	}
	if st.CA != object || st.Ceremony != d.Ceremony {
		return 0, errors.New("the statement names another CA or ceremony")
	}
	if len(d.Sigs) == 0 {
		return 0, errors.New("no root signature")
	}
	msg := []byte(d.Statement)
	for _, s := range d.Sigs {
		b, _ := pem.Decode([]byte(s.CertPEM))
		if b == nil {
			return 0, fmt.Errorf("root %s: no certificate", s.Chain)
		}
		if fp := sha256.Sum256(b.Bytes); hex.EncodeToString(fp[:]) != s.Fingerprint {
			return 0, fmt.Errorf("root %s: fingerprint does not match", s.Chain)
		}
		cert, err := x509.ParseCertificate(b.Bytes)
		if err != nil {
			return 0, fmt.Errorf("root %s: %v", s.Chain, err)
		}
		sig, err := base64.StdEncoding.DecodeString(s.Signature)
		if err != nil {
			return 0, fmt.Errorf("root %s: %v", s.Chain, err)
		}
		ok := false
		switch k := cert.PublicKey.(type) {
		case *mldsa.PublicKey:
			ok = mldsa.Verify(k, msg, sig, nil) == nil
		case *ecdsa.PublicKey:
			var dg []byte
			if k.Curve == elliptic.P384() {
				h := sha512.Sum384(msg)
				dg = h[:]
			} else {
				h := sha256.Sum256(msg)
				dg = h[:]
			}
			ok = ecdsa.VerifyASN1(k, dg, sig)
		case *rsa.PublicKey:
			h := sha256.Sum256(msg)
			ok = rsa.VerifyPKCS1v15(k, crypto.SHA256, h[:], sig) == nil
		}
		if !ok {
			return 0, fmt.Errorf("root %s: the signature does not verify", s.Chain)
		}
	}
	return len(d.Sigs), nil
}

func short(h string) string {
	if len(h) > 12 {
		return h[:12] + "…"
	}
	return h
}

func fail(line int, f string, a ...any) {
	fmt.Printf("BROKEN at line %d: "+f+"\n", append([]any{line}, a...)...)
	os.Exit(1)
}
