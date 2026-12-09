// Command auditverify checks an exported vdr-pki audit log offline (JSON Lines,
// from GET /pki/audit.jsonl in the console or ListPKIAudit's "line" fields).
// It needs no key and no network. For each record:
//
//	hash = SHA-256( previous hash bytes || the line with "hash":"" )
//
// the first record's previous hash is 64 zeros, and seq grows by one.
//
//	auditverify pki-audit.jsonl
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
	n := 0
	for sc.Scan() {
		line := sc.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var r struct {
			Seq  int64  `json:"seq"`
			Prev string `json:"prev"`
			Hash string `json:"hash"`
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
		prev, seq = r.Hash, r.Seq
		n++
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fmt.Printf("OK: %d records, seq 1 to %d, last hash %s\n", n, seq, prev)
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
