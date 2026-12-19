package monitoring

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"sync"
	"time"

	"gorm.io/gorm"
	"uptime-app/backend/internal/models"
)

var blocked = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"), netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("169.254.0.0/16"), netip.MustParsePrefix("172.16.0.0/12"), netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("192.168.0.0/16"), netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("224.0.0.0/4"), netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("2001:db8::/32"),
}

func publicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
		return false
	}
	// IPv6 translation and tunnelling ranges can conceal private IPv4 targets.
	if ip.Is6() && (!netip.MustParsePrefix("2000::/3").Contains(ip) || netip.MustParsePrefix("2002::/16").Contains(ip) || netip.MustParsePrefix("2001::/32").Contains(ip)) {
		return false
	}
	for _, prefix := range blocked {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

func safeDial(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	for _, ip := range addresses {
		if !publicIP(ip) {
			return nil, errors.New("address is not public")
		}
	}
	dialer := net.Dialer{}
	for _, ip := range addresses {
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
	}
	return nil, errors.New("could not connect to public address")
}

func newClient() *http.Client {
	return &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{DialContext: safeDial, DisableKeepAlives: true}, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 || (req.URL.Scheme != "http" && req.URL.Scheme != "https") {
			return errors.New("invalid redirect")
		}
		return nil
	}}
}

// Run schedules and stores monitor checks until the process exits. Failed database operations are logged and retried on the next tick.
func Run(db *gorm.DB) {
	client := newClient()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	var mu sync.Mutex
	running := make(map[uint]bool)
	slots := make(chan struct{}, 16)
	for range ticker.C {
		var monitors []models.Monitor
		if err := db.Order("last_checked_at ASC NULLS FIRST").Find(&monitors).Error; err != nil {
			log.Printf("load monitors: %v", err)
			continue
		}
		now := time.Now()
		for _, m := range monitors {
			if m.LastCheckedAt != nil && now.Unix()-m.LastCheckedAt.Unix() < int64(m.IntervalSeconds) {
				continue
			}
			mu.Lock()
			if running[m.ID] {
				mu.Unlock()
				continue
			}
			select {
			case slots <- struct{}{}:
				running[m.ID] = true
			default:
				mu.Unlock()
				continue
			}
			mu.Unlock()
			go func(m models.Monitor) {
				defer func() { mu.Lock(); delete(running, m.ID); mu.Unlock(); <-slots }()
				status, code := check(client, m.URL)
				checked := time.Now()
				if err := db.Model(&models.Monitor{}).Where("id = ? AND url = ?", m.ID, m.URL).Updates(map[string]any{"status": status, "status_code": code, "last_checked_at": checked}).Error; err != nil {
					log.Printf("save monitor %s: %v", strconv.FormatUint(uint64(m.ID), 10), err)
				}
			}(m)
		}
	}
}

func check(client *http.Client, url string) (string, *int) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "down", nil
	}
	resp, err := client.Do(req)
	if err != nil {
		return "down", nil
	}
	defer resp.Body.Close()
	code := resp.StatusCode
	if code >= 200 && code < 400 {
		return "up", &code
	}
	return "down", &code
}
