// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package pkg

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// IsBlockedIP rejects never-legit destinations (cloud metadata 169.254.0.0/16,
// link-local, multicast, unspecified) while allowing loopback/private hosts.
func IsBlockedIP(ip net.IP) bool {
	return ip.IsUnspecified() || ip.IsMulticast() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast()
}

// DialChecked resolves addr, skips blocked IPs, and dials a validated IP directly.
func DialChecked(ctx context.Context, network, addr string, timeout time.Duration) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	dialer := &net.Dialer{Timeout: timeout}
	var lastErr error
	for _, ip := range ips {
		if IsBlockedIP(ip.IP) {
			continue
		}
		conn, derr := dialer.DialContext(ctx, network, net.JoinHostPort(ip.IP.String(), port))
		if derr == nil {
			return conn, nil
		}
		lastErr = derr
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, errors.New("target address is blocked")
}

// NewSafeHTTPClient returns an http.Client with timeout and blocked-IP dial checks.
func NewSafeHTTPClient(timeout time.Duration) *http.Client {
	dialTimeout := timeout
	if dialTimeout <= 0 || dialTimeout > 10*time.Second {
		dialTimeout = 10 * time.Second
	}
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				return DialChecked(ctx, network, addr, dialTimeout)
			},
		},
	}
}
