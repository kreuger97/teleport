package main

import (
	"crypto/x509"
	"fmt"
	"os"
)

// Only opt in for this process. Leave explicitly configured TLS pools intact.
func init() {
	path := os.Getenv("TSH_CA_FILE")
	if path == "" {
		return
	}
	pem, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(pem) {
		fmt.Fprintln(os.Stderr, "TSH_CA_FILE: no PEM certificates")
		os.Exit(1)
	}
	original := os.Getenv("GODEBUG")
	if err := os.Setenv("GODEBUG", original+",x509usefallbackroots=1"); err != nil {
		panic(err)
	}
	x509.SetFallbackRoots(roots)
	if err := os.Setenv("GODEBUG", original); err != nil {
		panic(err)
	}
}
