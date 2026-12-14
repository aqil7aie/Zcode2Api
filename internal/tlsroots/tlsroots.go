// Package tlsroots provides an embedded Mozilla CA bundle for
// environments with no system CA store — notably Android/Termux, where
// a static Go binary finds no /etc/ssl/certs and every outbound HTTPS
// request fails with "x509: certificate signed by unknown authority".
//
// When a usable system store exists, Config returns nil and transports
// keep Go's default verification untouched. Only when the system store
// is missing/empty (or ZCODE2API_FORCE_EMBEDDED_CA=1) do transports get
// an explicit RootCAs pool built from the embedded bundle.
// InsecureSkipVerify is never used.
//
// Bundle: Mozilla roots via curl.se (cacert.pem, data as of
// 2026-12-03, 113 roots, sha256
// e356a5219f234da64b8589947e3a6f1ed9fc0906358c8d354d804bf3c0ff2f12).
// Refresh by replacing cacert.pem from https://curl.se/ca/cacert.pem.
package tlsroots

import (
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

//go:embed cacert.pem
var bundlePEM []byte

var (
	once   sync.Once
	pool   *x509.CertPool
	needed bool
)

// Standard locations Go's crypto/x509 searches on Linux
// (root_linux.go). If none yields a readable cert, the system pool is
// effectively empty even though SystemCertPool may not error.
var certFiles = []string{
	"/etc/ssl/certs/ca-certificates.crt",
	"/etc/pki/tls/certs/ca-bundle.crt",
	"/etc/ssl/certs/ca-bundle.crt",
	"/etc/pki/tls/cacert.pem",
	"/etc/pki/ca-trust/extracted/pem/tls-ca-bundle.pem",
	"/etc/ssl/cert.pem",
}

var certDirs = []string{
	"/etc/ssl/certs",
	"/etc/pki/tls/certs",
	"/etc/openssl/certs",
	"/var/lib/ca-certificates",
	"/usr/local/share/certs",
	"/etc/pki/ca-trust/extracted/pem",
}

func systemStoreUsable() bool {
	if f := os.Getenv("SSL_CERT_FILE"); f != "" {
		if st, err := os.Stat(f); err == nil && st.Size() > 0 {
			return true
		}
	}
	if d := os.Getenv("SSL_CERT_DIR"); d != "" {
		for _, dir := range filepath.SplitList(d) {
			if dirHasCerts(dir) {
				return true
			}
		}
	}
	for _, f := range certFiles {
		if st, err := os.Stat(f); err == nil && st.Size() > 0 {
			return true
		}
	}
	for _, d := range certDirs {
		if dirHasCerts(d) {
			return true
		}
	}
	return false
}

func dirHasCerts(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".pem") || strings.HasSuffix(name, ".crt") ||
			strings.HasSuffix(name, ".cer") {
			if st, err := e.Info(); err == nil && st.Size() > 0 {
				return true
			}
		}
	}
	return false
}

func initPool() {
	forced := os.Getenv("ZCODE2API_FORCE_EMBEDDED_CA") == "1"
	if !forced {
		if _, err := x509.SystemCertPool(); err == nil && systemStoreUsable() {
			return // system store fine; Config stays nil
		}
	}
	p := x509.NewCertPool()
	if !p.AppendCertsFromPEM(bundlePEM) {
		log.Printf("[tls] embedded CA bundle failed to parse; falling back to system pool")
		return
	}
	pool = p
	needed = true
	if forced {
		log.Printf("[tls] using embedded Mozilla CA bundle (forced by ZCODE2API_FORCE_EMBEDDED_CA)")
	} else {
		log.Printf("[tls] no system CA store found (Android/Termux?) — using embedded Mozilla CA bundle")
	}
}

// Needed reports whether the embedded bundle is in use.
func Needed() bool {
	once.Do(initPool)
	return needed
}

// Config returns a TLS config rooted at the embedded bundle, or nil
// when the system store is usable (keep Go defaults).
func Config() *tls.Config {
	once.Do(initPool)
	if !needed {
		return nil
	}
	return &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
}

// Apply installs Config on a transport when needed and returns it.
func Apply(t *http.Transport) *http.Transport {
	if cfg := Config(); cfg != nil {
		t.TLSClientConfig = cfg
	}
	return t
}

// InstallDefault applies the embedded roots to http.DefaultTransport,
// covering clients with a nil Transport and clones of the default.
// Call once, early in main, before any client is built.
func InstallDefault() {
	once.Do(initPool)
	if !needed {
		return
	}
	if dt, ok := http.DefaultTransport.(*http.Transport); ok {
		dt.TLSClientConfig = Config()
	}
}
