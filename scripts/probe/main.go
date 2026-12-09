// Command probe is the example-smoke harness's HTTP prober: fetch a URL,
// exit 0 when the status code matches the expectation, 1 otherwise; an
// optional third argument "user:pass" sends it as HTTP Basic Auth (the
// probe of an authenticated surface). Kept
// dependency-free and output-free so scripts/example-smoke.sh can use it
// from any module context.
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	minArgs      = 3
	maxArgs      = 4
	probeTimeout = 5 * time.Second
)

func main() {
	if len(os.Args) < minArgs || len(os.Args) > maxArgs {
		fmt.Fprintln(os.Stderr, "usage: probe <url> <want-status-code> [user:pass]")

		os.Exit(2)
	}

	url, want := os.Args[1], os.Args[2]

	client := &http.Client{Timeout: probeTimeout}

	//nolint:gosec // one-shot CLI probe: operator-supplied URL (the taint sink is the request and the call)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil) //nolint:gosec // operator-supplied URL
	if err != nil {
		fmt.Fprintf(os.Stderr, "probe %s: %v\n", url, err)

		os.Exit(1)
	}

	if len(os.Args) == maxArgs {
		user, pass, ok := strings.Cut(os.Args[3], ":")
		if !ok {
			fmt.Fprintln(os.Stderr, "usage: probe <url> <want-status-code> [user:pass]")

			os.Exit(2)
		}

		req.SetBasicAuth(user, pass)
	}

	res, err := client.Do(req) //nolint:gosec // one-shot CLI probe: operator-supplied URL
	if err != nil {
		fmt.Fprintf(os.Stderr, "probe %s: %v\n", url, err)

		os.Exit(1)
	}

	_, _ = io.Copy(io.Discard, res.Body)
	_ = res.Body.Close()

	if strconv.Itoa(res.StatusCode) != want {
		fmt.Fprintf(os.Stderr, "probe %s: status %s, want %s\n", url, res.Status, want)

		os.Exit(1)
	}
}
