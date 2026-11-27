package vdr

// Request signing (VDR1-HMAC-SHA256). The same code as the server's
// (go/internal/apiauth/signing.go); signer_test.go has the shared test vector.

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const (
	algorithm  = "VDR1-HMAC-SHA256"
	dateFormat = "20060102T150405Z"
)

func bodyHash(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func hmacSHA(key []byte, s string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(s))
	return m.Sum(nil)
}

func uriEncode(s string, path bool) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.' || c == '~' || (path && c == '/') {
			b.WriteByte(c)
		} else {
			b.WriteString("%" + strings.ToUpper(hex.EncodeToString([]byte{c})))
		}
	}
	return b.String()
}

func canonicalQuery(q url.Values) string {
	var parts []string
	for k, vs := range q {
		for _, v := range vs {
			parts = append(parts, uriEncode(k, false)+"="+uriEncode(v, false))
		}
	}
	sort.Strings(parts)
	return strings.Join(parts, "&")
}

// Sign adds the signature headers to r, whose body is body.
func Sign(r *http.Request, body []byte, keyID, secret string, now time.Time) {
	date := now.UTC().Format(dateFormat)
	bh := bodyHash(body)
	r.Header.Set("X-Vdr-Date", date)
	r.Header.Set("X-Vdr-Content-Sha256", bh)
	host := r.Host
	if host == "" {
		host = r.URL.Host
	}
	signed := []string{"host", "x-vdr-content-sha256", "x-vdr-date"}
	var hb strings.Builder
	for _, h := range signed {
		v := r.Header.Get(h)
		if h == "host" {
			v = host
		}
		hb.WriteString(h + ":" + strings.Join(strings.Fields(v), " ") + "\n")
	}
	path := r.URL.EscapedPath()
	if path == "" {
		path = "/"
	}
	canonical := strings.Join([]string{r.Method, uriEncode(path, true), canonicalQuery(r.URL.Query()), hb.String(), strings.Join(signed, ";"), bh}, "\n")
	day := date[:8]
	ch := sha256.Sum256([]byte(canonical))
	sts := algorithm + "\n" + date + "\n" + day + "/vdr_request\n" + hex.EncodeToString(ch[:])
	k := hmacSHA(hmacSHA([]byte("VDR1"+secret), day), "vdr_request")
	sig := hex.EncodeToString(hmacSHA(k, sts))
	r.Header.Set("Authorization", algorithm+" Credential="+keyID+"/"+day+", SignedHeaders="+strings.Join(signed, ";")+", Signature="+sig)
}
