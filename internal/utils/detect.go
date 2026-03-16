package utils

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var blockedCIDRs = mustPrefixes(
	"0.0.0.0/8",
	"10.0.0.0/8",
	"100.64.0.0/10",
	"127.0.0.0/8",
	"169.254.0.0/16",
	"172.16.0.0/12",
	"192.168.0.0/16",
	"224.0.0.0/4",
	"240.0.0.0/4",
	"::1/128",
	"fc00::/7",
	"fe80::/10",
)

func Detect(ctx context.Context, rawURL string) error {
	parsedURL, err := validateTargetURL(rawURL)
	if err != nil {
		return err
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   10,
			IdleConnTimeout:       90 * time.Second,
			ResponseHeaderTimeout: 3 * time.Second,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, parsedURL.String(), nil)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return fmt.Errorf("url unavailable, status=%d", resp.StatusCode)
	}

	return nil
}

func validateTargetURL(rawURL string) (*url.URL, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return nil, errors.New("invalid url")
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return nil, errors.New("only http and https urls are allowed")
	}

	hostname := parsedURL.Hostname()
	if hostname == "" {
		return nil, errors.New("missing host")
	}

	if isBlockedHost(hostname) {
		return nil, errors.New("target host is not allowed")
	}

	port := parsedURL.Port()
	if port != "" {
		portNum, err := strconv.Atoi(port)
		if err != nil {
			return nil, errors.New("invalid port")
		}
		if portNum != 80 && portNum != 443 {
			return nil, errors.New("target port is not allowed")
		}
	}

	ips, err := net.LookupIP(hostname)
	if err != nil {
		return nil, err
	}
	if len(ips) == 0 {
		return nil, errors.New("host can not be resolved")
	}

	for _, ip := range ips {
		if isBlockedIP(ip) {
			return nil, errors.New("target ip is not allowed")
		}
	}

	return parsedURL, nil
}

func isBlockedHost(host string) bool {
	host = strings.TrimSpace(strings.ToLower(host))
	return host == "localhost"
}

func isBlockedIP(ip net.IP) bool {
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return true
	}

	for _, prefix := range blockedCIDRs {
		if prefix.Contains(addr) {
			return true
		}
	}

	return false
}

func mustPrefixes(cidrs ...string) []netip.Prefix {
	prefixes := make([]netip.Prefix, 0, len(cidrs))
	for _, cidr := range cidrs {
		prefix, err := netip.ParsePrefix(cidr)
		if err != nil {
			panic(err)
		}
		prefixes = append(prefixes, prefix)
	}

	return prefixes
}
