package monitoring

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"testing"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPublicIP(t *testing.T) {
	for _, tc := range []struct {
		ip      string
		allowed bool
	}{
		{"8.8.8.8", true}, {"2606:4700:4700::1111", true}, {"127.0.0.1", false}, {"10.1.2.3", false}, {"169.254.169.254", false}, {"100.64.0.1", false}, {"::1", false}, {"::ffff:127.0.0.1", false}, {"fc00::1", false},
	} {
		if got := publicIP(netip.MustParseAddr(tc.ip)); got != tc.allowed {
			t.Errorf("publicIP(%s) = %v", tc.ip, got)
		}
	}
}

func TestCheck(t *testing.T) {
	for _, tc := range []struct {
		code int
		fail bool
		want string
	}{{200, false, "up"}, {404, false, "down"}, {500, false, "down"}, {0, true, "down"}} {
		client := &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
			if tc.fail {
				return nil, errors.New("offline")
			}
			return &http.Response{StatusCode: tc.code, Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header), Request: r}, nil
		})}
		status, code := check(client, "https://example.com")
		if status != tc.want || (!tc.fail && (code == nil || *code != tc.code)) || (tc.fail && code != nil) {
			t.Errorf("unexpected result: %s %v", status, code)
		}
	}
}

func TestSafeDialRejectsPrivateAddress(t *testing.T) {
	conn, err := safeDial(context.Background(), "tcp", "127.0.0.1:80")
	if conn != nil {
		conn.Close()
	}
	if err == nil {
		t.Fatal("loopback connection was allowed")
	}
}
