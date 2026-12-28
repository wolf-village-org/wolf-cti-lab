package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/net/html"
)

const maxArticle = 512 << 10

var jpArticlePath = regexp.MustCompile(`^/(at|wr)/[0-9]{4}/(at|wr)[0-9]{6}\.html$`)
var numericFragment = regexp.MustCompile(`^[0-9]{1,3}$`)
var googlePath = regexp.MustCompile(`^/blog/topics/threat-intelligence/[a-zA-Z0-9-]+/?$`)

// Only the two known publishers' feed items are eligible. Links in articles,
// redirects and URLs submitted by users never become HTTP requests.
func articleLocation(provider, raw string) (string, string, bool) {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.RawPath != "" || u.RawFragment != "" || strings.Contains(raw, "%") {
		return "", "", false
	}
	fragment := u.Fragment
	u.Fragment = ""
	switch provider {
	case "google":
		return u.String(), "", u.Host == "cloud.google.com" && googlePath.MatchString(u.Path) && fragment == ""
	case "jpcert":
		m := jpArticlePath.FindStringSubmatch(u.Path)
		if u.Host != "www.jpcert.or.jp" || len(m) != 3 || m[1] != m[2] || m[1] == "wr" && !numericFragment.MatchString(fragment) || m[1] == "at" && fragment != "" {
			return "", "", false
		}
		return u.String(), fragment, true
	}
	return "", "", false
}

func publicIP(a netip.Addr) bool {
	a = a.Unmap()
	if !a.IsGlobalUnicast() || a.IsPrivate() || a.IsLoopback() || a.IsLinkLocalUnicast() || a.Zone() != "" {
		return false
	}
	// Reject translation, reserved, testing and documentation networks too.
	for _, p := range []string{"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20"} {
		if netip.MustParsePrefix(p).Contains(a) {
			return false
		}
	}
	return a.Is4() || netip.MustParsePrefix("2000::/3").Contains(a)
}
func dialPublic(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, e := net.SplitHostPort(address)
	if e != nil || port != "443" {
		return nil, errors.New("invalid destination")
	}
	addrs, e := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if e != nil || len(addrs) == 0 {
		return nil, errors.New("DNS resolution failed")
	}
	var dial net.Dialer
	dial.Timeout = 5 * time.Second
	for _, ip := range addrs {
		if !publicIP(ip) {
			return nil, errors.New("destination is not public")
		}
	}
	// Dial the address that was checked, leaving the hostname for TLS verification.
	for _, ip := range addrs {
		if c, err := dial.DialContext(ctx, "tcp", net.JoinHostPort(ip.String(), port)); err == nil {
			return c, nil
		}
	}
	return nil, errors.New("connection failed")
}

var publicTransport = &http.Transport{DialContext: dialPublic, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}, TLSHandshakeTimeout: 8 * time.Second, ResponseHeaderTimeout: 18 * time.Second, IdleConnTimeout: 30 * time.Second, MaxResponseHeaderBytes: 64 << 10, MaxIdleConns: 6, MaxConnsPerHost: 2}

func readPublisherPage(ctx context.Context, provider, raw string) ([]byte, error) {
	addr, _, ok := articleLocation(provider, raw)
	if !ok {
		return nil, errors.New("outside article allowlist")
	}
	req, e := http.NewRequestWithContext(ctx, "GET", addr, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("User-Agent", "WOLF-CTI-Lab/1.0 research feed reader")
	req.Header.Set("Accept", "text/html")
	client := http.Client{Transport: publicTransport, Timeout: 14 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := client.Do(req)
	if e != nil {
		return nil, errors.New("article request failed")
	}
	defer res.Body.Close()
	typ, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if res.StatusCode != 200 || typ != "text/html" {
		return nil, errors.New("unexpected article response")
	}
	const limit = 2 << 20
	b, e := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if e != nil || len(b) > limit || !utf8.Valid(b) {
		return nil, errors.New("invalid article size or encoding")
	}
	return b, nil
}
func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// The body is stored and displayed as plain text only. Keep paragraph and
// section boundaries so separate incidents are never joined by a window.
func articleText(b []byte, fragment string, embedded bool) string {
	if len(b) == 0 || len(b) > 2<<20 || !utf8.Valid(b) {
		return ""
	}
	root, e := html.Parse(bytes.NewReader(b))
	if e != nil {
		return ""
	}
	if !embedded {
		node := findNode(root, func(n *html.Node) bool { return n.Data == "article" })
		if node == nil {
			node = findNode(root, func(n *html.Node) bool { return n.Data == "main" })
		}
		if node == nil {
			return ""
		}
		root = node
	}
	var out strings.Builder
	capture, done := fragment == "", false
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if done || out.Len() > maxArticle {
			return
		}
		if n.Type == html.TextNode {
			if capture {
				out.WriteString(strings.ReplaceAll(n.Data, "\n", " "))
			}
			return
		}
		if n.Type == html.ElementNode {
			switch n.Data {
			case "script", "style", "svg", "noscript", "nav", "header", "footer", "form", "button", "aside", "iframe", "template", "object", "canvas":
				return
			}
			if n.Data == "a" && fragment != "" {
				name := attr(n, "name")
				if name == "" {
					name = attr(n, "id")
				}
				if numericFragment.MatchString(name) {
					if capture && name != fragment {
						done = true
						return
					}
					capture = name == fragment
				}
			}
			switch n.Data {
			case "br", "p", "div", "section", "pre", "li", "tr", "h1", "h2", "h3", "h4", "h5", "h6":
				if capture {
					out.WriteByte('\n')
					defer out.WriteByte('\n')
				}
			case "td", "th":
				if capture {
					out.WriteByte(' ')
				}
			}
		}
		for v := n.FirstChild; v != nil; v = v.NextSibling {
			walk(v)
		}
	}
	walk(root)
	if out.Len() > maxArticle {
		return ""
	}
	lines := []string{}
	for _, line := range strings.Split(out.String(), "\n") {
		if s := cleanText(line); s != "" {
			lines = append(lines, s)
		}
	}
	return strings.Join(lines, "\n")
}
func findNode(root *html.Node, test func(*html.Node) bool) *html.Node {
	if root.Type == html.ElementNode && test(root) {
		return root
	}
	for c := root.FirstChild; c != nil; c = c.NextSibling {
		if v := findNode(c, test); v != nil {
			return v
		}
	}
	return nil
}

func prepareArticles(ctx context.Context, provider string, docs []intelDoc) error {
	var cached = map[string][]byte{}
	calls, total := 0, 0
	for i := range docs {
		d := &docs[i]
		addr, fragment, ok := articleLocation(provider, d.URL)
		if !ok {
			d.body = ""
			d.bodyStatus = "unapproved"
			continue
		}
		if provider == "google" && len(d.body) >= 600 {
			d.bodyStatus = "feed"
		} else {
			d.body = ""
			page, hit := cached[addr]
			if !hit {
				if calls >= 20 {
					d.bodyStatus = "limit"
					continue
				}
				if calls > 0 {
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-time.After(650 * time.Millisecond):
					}
				}
				calls++
				page, _ = readPublisherPage(ctx, provider, d.URL)
				cached[addr] = page
			}
			d.body = articleText(page, fragment, false)
			d.bodyStatus = "page"
		}
		if d.body == "" {
			d.bodyStatus = "unavailable"
			continue
		}
		if total+len(d.body) > 8<<20 {
			d.body = ""
			d.bodyStatus = "limit"
			continue
		}
		total += len(d.body)
	}
	return ctx.Err()
}

func articleMessage(docs []intelDoc) string {
	if len(docs) == 0 || docs[0].bodyStatus == "" {
		return ""
	}
	n := 0
	for _, d := range docs {
		if d.body != "" {
			n++
		}
	}
	return fmt.Sprintf("Article text %d / %d", n, len(docs))
}

func articleTerms(text string) []string {
	out := cvePattern.FindAllString(text, 128)
	for _, s := range attID.FindAllString(text, 100) {
		out = append(out, s)
	}
	for i := range out {
		out[i] = norm(out[i])
	}
	slices.Sort(out)
	return slices.Compact(out)
}
