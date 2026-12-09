// Command vdr-pki-bind keeps the certificates of a vdr-pki binding in a folder,
// for services that read files (nginx, HAProxy, Caddy, Postfix, …):
// <chain>.key, <chain>.crt (certificate and intermediate) and bundle.pem.
// It renews before the certificates are due and runs the hook after a change
// (for example "systemctl reload nginx").
//
//	vdr-pki-bind --token-file /etc/vdr-pki-bind/token --dir /etc/vdr-pki-bind/certs [--hook CMD] [--once]
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"vdrtech.ai/sdk-go/pkibind"
)

func main() {
	tokenFile := flag.String("token-file", "", "file with the binding token (mode 600)")
	dir := flag.String("dir", "", "folder for the keys, certificates and bundle")
	endpoint := flag.String("endpoint", pkibind.DefaultEndpoint, "binding endpoint")
	hook := flag.String("hook", "", "command to run after new certificates (sh -c)")
	once := flag.Bool("once", false, "sync once and exit")
	interval := flag.Duration("interval", time.Hour, "time between checks")
	flag.Parse()
	log.SetFlags(log.LstdFlags | log.LUTC)
	if *tokenFile == "" || *dir == "" {
		flag.Usage()
		os.Exit(2)
	}
	if fi, err := os.Stat(*tokenFile); err == nil && fi.Mode().Perm()&0o077 != 0 {
		log.Fatalf("%s must be readable by its owner only (chmod 600)", *tokenFile)
	}
	tb, err := os.ReadFile(*tokenFile)
	if err != nil {
		log.Fatal(err)
	}
	m := &pkibind.Manager{Endpoint: *endpoint, Token: strings.TrimSpace(string(tb)), Dir: *dir}
	m.OnUpdate = func(chains []string) {
		log.Printf("new certificates: %s", strings.Join(chains, ", "))
		if *hook != "" {
			out, err := exec.Command("sh", "-c", *hook).CombinedOutput()
			if err != nil {
				log.Printf("hook: %v %s", err, out)
			}
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if *once {
		ch, err := m.Sync(ctx)
		if err != nil {
			log.Fatal(err)
		}
		for _, c := range m.Certificates() {
			fmt.Printf("%s  %s  not after %s\n", c.Leaf.SerialNumber.Text(16), c.Leaf.PublicKeyAlgorithm, c.Leaf.NotAfter.Format(time.RFC3339))
		}
		if len(ch) == 0 {
			fmt.Println("nothing due")
		}
		return
	}
	m.Run(ctx, *interval, func(err error) { log.Printf("sync: %v", err) })
}
