package server

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/bolgov0zero/linager/internal/protocol"
)

// conn is one connected agent.
type conn struct {
	ws      *websocket.Conn
	key     ed25519.PrivateKey
	mu      sync.Mutex
	seq     uint64
	cancel  context.CancelFunc
	version string
	kex     string // the TLS key exchange of the connection of the agent
	state   *connState
}

func (c *conn) send(ctx context.Context, typ string, payload any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.seq++
	env, err := protocol.Sign(c.key, typ, c.seq, payload)
	if err != nil {
		return err
	}
	b, err := json.Marshal(env)
	if err != nil {
		return err
	}
	return c.ws.Write(ctx, websocket.MessageText, b)
}

// openMessage reads a message of an agent, an envelope or the binary form of stream output, and checks its signature.
func openMessage(pub ed25519.PublicKey, kind websocket.MessageType, b []byte) (*protocol.Envelope, error) {
	if kind == websocket.MessageBinary {
		seq, d, err := protocol.ParseStream(pub, b, time.Now())
		if err != nil {
			return nil, err
		}
		return &protocol.Envelope{V: int(b[1]), Seq: seq, Type: protocol.TypeStreamData, Stream: &d}, nil
	}
	var env protocol.Envelope
	if err := json.Unmarshal(b, &env); err != nil {
		return nil, err
	}
	env.Stream = nil
	if err := protocol.Verify(pub, &env, time.Now()); err != nil {
		return nil, err
	}
	return &env, nil
}

// Hub tracks connected agents by server id.
type Hub struct {
	mu    sync.RWMutex
	conns map[string]*conn
	// qs are the Quick Support computers that are connected now (their connections are in conns too); they exist only here.
	qs map[string]*QSComputer
	// OnChange is called (without locks held) when an agent connects or disconnects.
	OnChange func(serverID string, online bool)
}

// NewHub creates an empty hub.
func NewHub() *Hub { return &Hub{conns: map[string]*conn{}, qs: map[string]*QSComputer{}} }

func (h *Hub) add(id string, c *conn) {
	h.mu.Lock()
	old := h.conns[id]
	h.conns[id] = c
	h.mu.Unlock()
	if old != nil {
		old.cancel()
		_ = old.ws.Close(websocket.StatusPolicyViolation, "replaced by a new connection")
	} else if h.OnChange != nil {
		h.OnChange(id, true)
	}
}

func (h *Hub) remove(id string, c *conn) {
	h.mu.Lock()
	removed := h.conns[id] == c
	if removed {
		delete(h.conns, id)
	}
	h.mu.Unlock()
	if removed && h.OnChange != nil {
		h.OnChange(id, false)
	}
}

// Online reports whether the agent is connected.
func (h *Hub) Online(id string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.conns[id] != nil
}

// KeyExchange is the TLS key exchange of the connection of an agent, empty when it is not connected.
func (h *Hub) KeyExchange(id string) string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if c := h.conns[id]; c != nil {
		return c.kex
	}
	return ""
}

// OnlineIDs lists the connected agents.
func (h *Hub) OnlineIDs() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	ids := make([]string, 0, len(h.conns))
	for id := range h.conns {
		if h.qs[id] == nil { // a Quick Support computer is not a server: no updates, no metrics, no change of port
			ids = append(ids, id)
		}
	}
	return ids
}

// Send signs and sends a command to a connected agent.
func (h *Hub) Send(ctx context.Context, id, typ string, payload any) error {
	h.mu.RLock()
	c := h.conns[id]
	h.mu.RUnlock()
	if c == nil {
		return errors.New("agent is offline")
	}
	return c.send(ctx, typ, payload)
}

// Drop closes an agent connection so that the agent connects again, which it does by itself: to a new server certificate,
// or with a new certificate of its own.
func (h *Hub) Drop(id string) {
	h.mu.Lock()
	c := h.conns[id]
	delete(h.conns, id)
	h.mu.Unlock()
	if c != nil {
		c.cancel()
		_ = c.ws.Close(websocket.StatusServiceRestart, "certificate changed")
	}
}

// Kick closes an agent connection (used after a server is deleted).
func (h *Hub) Kick(id string) {
	h.mu.Lock()
	c := h.conns[id]
	delete(h.conns, id)
	h.mu.Unlock()
	if c != nil {
		c.cancel()
		_ = c.ws.Close(websocket.StatusPolicyViolation, "server removed")
	}
}
