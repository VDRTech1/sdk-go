package vdr

import (
	"bytes"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// The server's test vector (go/internal/apiauth/signing_test.go).
func TestVector(t *testing.T) {
	body := `{"name":"web-1"}`
	r := httptest.NewRequest("POST", "https://api.vdrtech.ai/v1/compute/instances?b=2&a=1&a=0", bytes.NewReader([]byte(body)))
	Sign(r, []byte(body), "VDRKAAAAAAAAAAAAAAAA", "test-secret-not-real", time.Date(2026, 11, 27, 10, 15, 0, 0, time.UTC))
	const want = "024daab4cb1e5b42cdc8c328c3e33dd61270eea89b923b368d6d0d6c896b3471"
	if !strings.HasSuffix(r.Header.Get("Authorization"), "Signature="+want) {
		t.Fatal(r.Header.Get("Authorization"))
	}
}
