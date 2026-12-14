package tlsroots

import (
	"crypto/x509"
	"strings"
	"testing"
)

func TestEmbeddedBundleLoads(t *testing.T) {
	if n := strings.Count(string(bundlePEM), "BEGIN CERTIFICATE"); n < 100 {
		t.Fatalf("embedded bundle has only %d roots", n)
	}
	p := x509.NewCertPool()
	if !p.AppendCertsFromPEM(bundlePEM) {
		t.Fatal("embedded bundle does not parse")
	}
}
