package spec

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"sync"
	"syscall"
	"time"
)

type webTarget struct {
	address string
	raw     string
}

type webProbe func([]webTarget) map[webTarget]webResult

// A GitHub file page returns 200 even for a missing line or heading.
// Only fetch source for a selection in an immutable version of the file.
var githubBlob = regexp.MustCompile(`^https://github\.com/([\w.-]+/[\w.-]+)/blob/([a-fA-F0-9]{40}/[^?]+)$`)

func webDestination(u *url.URL) webTarget {
	fragment := u.Fragment
	u.Fragment, u.RawFragment = "", ""
	target := webTarget{address: u.String()}
	if match := githubBlob.FindStringSubmatch(target.address); match != nil &&
		(lineAnchor.MatchString(fragment) || fragment != "" && isMarkdown(u.Path)) {
		target.raw = "https://raw.githubusercontent.com/" + match[1] + "/" + match[2]
	}
	return target
}

// Unreachable from this machine is different from a confirmed missing page.
type webResult struct {
	err      error
	broken   bool
	lines    int
	headings map[string]bool
}

var sharedNetwork = netip.MustParsePrefix("100.64.0.0/10")

func publicAddress(address string) bool {
	endpoint, err := netip.ParseAddrPort(address)
	if err != nil {
		return false
	}
	ip := endpoint.Addr().Unmap()
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !sharedNetwork.Contains(ip)
}

func webClient() *http.Client {
	// Check the actual destination after DNS resolution, including on redirects.
	// A document must not turn a local check into requests to internal services.
	dialer := &net.Dialer{Control: func(_, address string, _ syscall.RawConn) error {
		if !publicAddress(address) {
			return fmt.Errorf("not a public web address")
		}
		return nil
	}}
	return &http.Client{
		Timeout:   8 * time.Second,
		Transport: &http.Transport{DialContext: dialer.DialContext, ForceAttemptHTTP2: true},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 || req.URL.User != nil || (req.URL.Scheme != "https" && req.URL.Scheme != "http") {
				return fmt.Errorf("invalid or excessive redirects")
			}
			req.Header.Del("Referer")
			return nil
		},
	}
}

func probeWeb(ctx context.Context, client *http.Client, target webTarget) webResult {
	method := http.MethodHead
	for {
		req, err := http.NewRequestWithContext(ctx, method, target.address, nil)
		if err != nil {
			return webResult{err: err, broken: true}
		}
		resp, err := client.Do(req)
		if err != nil {
			return webResult{err: err}
		}
		resp.Body.Close()
		code := resp.StatusCode
		if method == http.MethodHead && (code == 405 || code == 501 || code == 403) {
			method = http.MethodGet
			continue
		}
		if code < 200 || code >= 300 {
			return webResult{err: fmt.Errorf("HTTP %d", code), broken: code == 404 || code == 410 || code == 400}
		}
		break
	}
	if target.raw == "" {
		return webResult{}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.raw, nil)
	if err != nil {
		return webResult{err: err}
	}
	resp, err := client.Do(req)
	if err != nil {
		return webResult{err: err}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return webResult{err: fmt.Errorf("cannot check lines: HTTP %d", resp.StatusCode)}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSourceBytes+1))
	if err != nil {
		return webResult{err: err}
	}
	if len(data) > maxSourceBytes {
		return webResult{err: fmt.Errorf("could not read source within 4 MiB")}
	}
	result := webResult{lines: lineCount(data)}
	if isMarkdown(target.raw) {
		result.headings, result.err = contextAnchors(data)
	}
	return result
}

func checkWebLinks(urls []webTarget) map[webTarget]webResult {
	client := webClient()
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	results := make(map[webTarget]webResult, len(urls))
	var mu sync.Mutex
	var wg sync.WaitGroup
	jobs := make(chan webTarget)
	for range min(6, len(urls)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for address := range jobs {
				result := probeWeb(ctx, client, address)
				mu.Lock()
				results[address] = result
				mu.Unlock()
			}
		}()
	}
	for _, address := range urls {
		jobs <- address
	}
	close(jobs)
	wg.Wait()
	return results
}
