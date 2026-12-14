package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"time"

	"zcode2api/internal/config"
	"zcode2api/internal/gateway"
	"zcode2api/internal/tlsroots"
)

// fixResolverForAndroid: on Android/Termux there is no /etc/resolv.conf,
// so Go's pure resolver has no nameservers and every upstream dial fails
// with "no such host". When resolv.conf is missing or has no nameserver
// line, point the default resolver at public DNS. All upstream clients
// use net.Dialer with a nil Resolver (or the default transport), so
// net.DefaultResolver covers them. Harmless on desktop: a readable
// resolv.conf with a nameserver leaves everything untouched.
func fixResolverForAndroid() {
	if b, err := os.ReadFile("/etc/resolv.conf"); err == nil &&
		strings.Contains(string(b), "nameserver") {
		return
	}
	servers := []string{"1.1.1.1:53", "8.8.8.8:53"}
	net.DefaultResolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: 5 * time.Second}
			var lastErr error
			for _, s := range servers {
				conn, err := d.DialContext(ctx, "udp", s)
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			return nil, lastErr
		},
	}
	log.Printf("[dns] no usable /etc/resolv.conf (Android/Termux?) — using public DNS %v", servers)
}

// printBanner mirrors the GLM-ZAI-2API startup banner.
func printBanner() {
	cyan, yellow, magenta, green, reset := "\033[36m", "\033[33m", "\033[35m", "\033[32m", "\033[0m"
	fmt.Println()
	fmt.Println(cyan + "  ███████╗ ██████╗ ██████╗ ██████╗ ███████╗██████╗  █████╗ ██████╗ ██╗" + reset)
	fmt.Println(cyan + "  ╚══███╔╝██╔════╝██╔═══██╗██╔══██╗██╔════╝╚════██║██╔══██╗██╔══██╗██║" + reset)
	fmt.Println(cyan + "    ███╔╝ ██║     ██║   ██║██║  ██║█████╗   █████╔╝███████║██████╔╝██║" + reset)
	fmt.Println(cyan + "   ███╔╝  ██║     ██║   ██║██║  ██║██╔══╝  ██╔═══╝ ██╔══██║██╔═══╝ ██║" + reset)
	fmt.Println(cyan + "  ███████╗╚██████╗╚██████╔╝██████╔╝███████╗███████╗██║  ██║██║     ██║" + reset)
	fmt.Println(cyan + "  ╚═════╝  ╚═════╝ ╚═════╝ ╚═════╝ ╚═════╝ ╚═════╝ ╚═╝  ╚═╝╚═╝     ╚═╝" + reset)
	fmt.Println()
	fmt.Println(yellow + "  📧 Telegram:" + reset + " https://t.me/D3_vin")
	fmt.Println(magenta + "  👤 Author:" + reset + " @D3vin_dev")
	fmt.Println(green + "  🔗 GitHub:" + reset + " https://github.com/D3-vin/Zcode2Api")
	fmt.Println(cyan + "  📦 Version:" + reset + " " + config.AppVersion)
	fmt.Println()
}

func main() {
	fixResolverForAndroid()
	printBanner()
	config.LoadDotEnv()
	// LOG_FILE: empty (default) = console only; a path = logs ALSO go to
	// that file (truncated each start) — the console keeps printing in parallel
	if lf := strings.TrimSpace(os.Getenv("LOG_FILE")); lf != "" {
		if f, err := os.OpenFile(lf, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644); err == nil {
			log.SetOutput(io.MultiWriter(f, os.Stderr))
			fmt.Println("  logging to " + lf)
		} else {
			fmt.Println("  LOG_FILE unavailable, console logging: " + err.Error())
		}
	}
	// This machine routes egress through a local mitmproxy via env vars
	// (http_proxy=127.0.0.1:18787, SSL_CERT_FILE=mitm CA). zcode.z.ai direct
	// egress serves the real Sectigo chain, so scrub the mitm env: the server
	// must go direct with system roots like in production.
	config.ScrubMitmEnv()
	tlsroots.InstallDefault()
	cfg := config.LoadConfig()
	s, err := gateway.NewServer(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer s.Close()
	log.Fatal(s.ListenAndServe())
}
