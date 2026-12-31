// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package ws

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/zhenorzz/goploy/config"
)

type allowAllMessage struct {
	Text    string              `json:"text"`
	OnCheck func(client *Client) `json:"-"`
}

func (m allowAllMessage) CanSendTo(client *Client) error {
	if m.OnCheck != nil {
		m.OnCheck(client)
	}
	return nil
}

func newTestWSConnPair(t *testing.T) (serverConn, clientConn *websocket.Conn) {
	t.Helper()
	ch := make(chan *websocket.Conn, 1)
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade failed: %v", err)
			return
		}
		ch <- c
	}))
	t.Cleanup(srv.Close)

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	cc, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { _ = cc.Close() })

	sc := <-ch
	t.Cleanup(func() { _ = sc.Close() })
	return sc, cc
}

func newTestHub() *Hub {
	h := &Hub{
		Data:       make(chan *Data),
		clients:    make(map[*Client]bool),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		ticker:     make(chan *Client),
	}
	go h.run()
	return h
}

func TestHubRunNoDeadlockOnTickerWriteError(t *testing.T) {
	h := newTestHub()
	badServerConn, _ := newTestWSConnPair(t)
	goodServerConn, goodClientConn := newTestWSConnPair(t)

	badClient := &Client{Conn: badServerConn}
	goodClient := &Client{Conn: goodServerConn}
	h.Register <- badClient
	h.Register <- goodClient

	// Closing the server-side conn makes the next PingMessage write fail.
	_ = badServerConn.Close()

	done := make(chan struct{})
	go func() {
		h.ticker <- badClient
		h.Data <- &Data{Type: TypeProject, Message: allowAllMessage{Text: "after-ping-error"}}
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("hub.run deadlocked on ticker write error")
	}

	_ = goodClientConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	var got struct {
		Type    int             `json:"type"`
		Message allowAllMessage `json:"message"`
	}
	if err := goodClientConn.ReadJSON(&got); err != nil {
		t.Fatalf("healthy client failed to receive broadcast: %v", err)
	}
	if got.Message.Text != "after-ping-error" {
		t.Fatalf("unexpected message: %+v", got)
	}
}

func TestHubRunNoDeadlockOnDataWriteError(t *testing.T) {
	h := newTestHub()
	badServerConn, _ := newTestWSConnPair(t)
	goodServerConn, goodClientConn := newTestWSConnPair(t)

	badClient := &Client{Conn: badServerConn}
	goodClient := &Client{Conn: goodServerConn}
	h.Register <- badClient
	h.Register <- goodClient

	// Closing the server-side conn makes the next WriteJSON fail.
	_ = badServerConn.Close()

	// Round 1: badClient write fails and must be removed without deadlocking.
	round1Done := make(chan struct{})
	go func() {
		h.Data <- &Data{Type: TypeProject, Message: allowAllMessage{Text: "round-1"}}
		close(round1Done)
	}()

	select {
	case <-round1Done:
	case <-time.After(2 * time.Second):
		t.Fatal("hub.run deadlocked on round-1 data write error")
	}

	_ = goodClientConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	var got struct {
		Type    int             `json:"type"`
		Message allowAllMessage `json:"message"`
	}
	if err := goodClientConn.ReadJSON(&got); err != nil {
		t.Fatalf("healthy client failed to receive round-1 broadcast: %v", err)
	}
	if got.Message.Text != "round-1" {
		t.Fatalf("unexpected round-1 message: %+v", got)
	}

	// Round 2: verify badClient was actually removed and no longer visited, while goodClient still receives broadcasts.
	visited := make(map[*Client]bool)
	round2Done := make(chan struct{})
	go func() {
		h.Data <- &Data{
			Type: TypeProject,
			Message: allowAllMessage{
				Text: "round-2",
				OnCheck: func(c *Client) {
					visited[c] = true
				},
			},
		}
		close(round2Done)
	}()

	select {
	case <-round2Done:
	case <-time.After(2 * time.Second):
		t.Fatal("hub.run deadlocked on round-2 broadcast")
	}

	_ = goodClientConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if err := goodClientConn.ReadJSON(&got); err != nil {
		t.Fatalf("healthy client failed to receive round-2 broadcast: %v", err)
	}
	if got.Message.Text != "round-2" {
		t.Fatalf("unexpected round-2 message: %+v", got)
	}
	if visited[badClient] {
		t.Fatal("badClient was not removed after round-1 write error")
	}
	if !visited[goodClient] {
		t.Fatal("goodClient was not visited during round-2 broadcast")
	}
}

func TestCheckOrigin(t *testing.T) {
	origCORS := config.Toml.CORS
	defer func() { config.Toml.CORS = origCORS }()

	config.Toml.CORS = config.CORSConfig{
		Enabled:     true,
		Origins:     "https://ui.example.com, http://localhost:8000",
		Credentials: true,
	}

	tests := []struct {
		name   string
		host   string
		origin string
		want   bool
	}{
		{"same host", "goploy.example.com", "https://goploy.example.com", true},
		{"same host with port", "127.0.0.1:3001", "http://127.0.0.1:3001", true},
		{"substring host spoofing rejected", "goploy.example.com", "https://goploy.example.com.evil.com", false},
		{"different port rejected", "127.0.0.1:3001", "http://127.0.0.1:9999", false},
		{"empty origin rejected", "goploy.example.com", "", false},
		{"exact cors whitelist allowed", "goploy.example.com", "https://ui.example.com", true},
		{"partial cors prefix rejected", "goploy.example.com", "https://ui.example", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := &http.Request{Host: tc.host, Header: http.Header{}}
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if got := checkOrigin(req); got != tc.want {
				t.Fatalf("checkOrigin(host=%q, origin=%q) = %v, want %v", tc.host, tc.origin, got, tc.want)
			}
		})
	}
}
