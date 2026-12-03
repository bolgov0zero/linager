package agent

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/bolgov0zero/linager/internal/assist"
	"github.com/bolgov0zero/linager/internal/protocol"
	"github.com/bolgov0zero/linager/internal/qsfile"
)

// Quick Support: the connection of the program a person starts to be helped once. It speaks the protocol of an agent, with a key
// made for this run and nothing written to the computer, and it does nothing before the person allowed it: the operator who opens
// the Assistant is named in a question on the screen, and only after a yes do the screen, the keys, the files, the terminal and the
// task manager answer. The rule is kept here, on the computer, whatever the server asks.

// QSOperator is the person who asks to connect.
type QSOperator struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// States of the connection to the server, for QSUI.Status.
const (
	QSConnecting = "connecting"
	QSOnline     = "online"
)

// QSUI is the window of the program.
type QSUI interface {
	// Status tells whether the server is reached.
	Status(state string)
	// Ask asks the person to allow the operator. False when refused, when the time ran out or when ctx ends (the operator gave up).
	Ask(ctx context.Context, op QSOperator) bool
	// Session says who is allowed now; nil: nobody.
	Session(op *QSOperator)
}

// QSOptions configure a Quick Support connection.
type QSOptions struct {
	Config   qsfile.Config
	Version  string
	User     string
	Elevated bool
	// Session is the session of Windows of the window: what the operator is shown when asking for the console.
	Session uint32
	UI      QSUI
	// Disconnect carries the wish of the person to end the connection.
	Disconnect <-chan struct{}
	// Cmds and Streams are what the computer can do (QSPlatform on Windows).
	Cmds    map[string]CmdFunc
	Streams map[string]StreamFunc
	Log     *slog.Logger

	AskTimeout time.Duration // default 60 s
	Grace      time.Duration // how long a yes stays after the Assistant closed, default 30 s
	PingEvery  time.Duration // default 10 s

	// Key is the identity of the computer; nil makes one for this run. A copy of the program with the rights of an
	// administrator takes the key of the one it replaces, so the server sees the same computer.
	Key ed25519.PrivateKey
	// Approved is an operator the person has allowed already, in the program this one replaces: for ApprovedFor (default
	// 90 s) the Assistant of that operator opens without another question.
	Approved    *QSOperator
	ApprovedFor time.Duration
	// Elevate is closed when a copy of the program takes over: the server is told, and RunQS returns ErrQSHandover.
	Elevate <-chan struct{}
}

// ErrQSHandover is the end of a program that a copy with more rights replaces.
var ErrQSHandover = errors.New("handed over to a copy with the rights of an administrator")

// The modules of a stream or a command that need no yes of the person: the list of the sessions of Windows is asked before the
// Assistant opens.
var qsOpenCmds = map[string]bool{"assistant.sessions": true}

var errNotAllowed = errors.New("the person at the computer has not allowed this connection")

// qsGate keeps what the person allowed.
type qsGate struct {
	o QSOptions

	mu     sync.Mutex
	op     *QSOperator // who is allowed
	active int         // open Assistants of that operator
	asking bool
	timer  *time.Timer
	// ctx lives as long as the yes: everything the operator started ends with it
	ctx    context.Context
	cancel context.CancelFunc
}

// allowedCtx is the context of the current yes, or nil.
func (g *qsGate) allowedCtx() context.Context {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.op == nil {
		return nil
	}
	return g.ctx
}

// drop takes the yes back.
func (g *qsGate) drop() {
	g.mu.Lock()
	g.dropLocked()
}

// dropLocked is drop with the lock held; it releases it.
func (g *qsGate) dropLocked() {
	had := g.op != nil
	cancel := g.cancel
	g.op, g.active, g.ctx, g.cancel = nil, 0, nil, nil
	if g.timer != nil {
		g.timer.Stop()
		g.timer = nil
	}
	g.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if had {
		g.o.UI.Session(nil)
	}
}

// enter allows an Assistant of the operator, asking the person when there is no yes for them. The returned context ends when the
// yes is taken back; leave must be called when the Assistant closes.
func (g *qsGate) enter(ctx context.Context, op QSOperator, waiting func()) (context.Context, func(), error) {
	g.mu.Lock()
	if g.asking || (g.op != nil && g.op.ID != op.ID && g.active > 0) {
		g.mu.Unlock()
		return nil, nil, errBusy
	}
	if g.op != nil && g.op.ID != op.ID { // the grace of someone else: their yes ends, the new one asks
		g.dropLocked()
		g.mu.Lock()
	}
	ask := g.op == nil
	if ask {
		g.asking = true
	}
	g.mu.Unlock()
	if ask {
		waiting()
		actx, done := context.WithTimeout(ctx, g.o.AskTimeout)
		ok := g.o.UI.Ask(actx, op)
		done()
		g.mu.Lock()
		g.asking = false
		if !ok || ctx.Err() != nil {
			g.mu.Unlock()
			return nil, nil, errors.New(assist.ReasonDenied)
		}
		if g.ctx == nil {
			g.ctx, g.cancel = context.WithCancel(context.Background())
		}
		g.mu.Unlock()
	}
	g.mu.Lock()
	if g.ctx == nil { // the yes was taken back this moment
		g.mu.Unlock()
		return nil, nil, errors.New(assist.ReasonDisconnected)
	}
	who := op
	g.op = &who
	g.active++
	if g.timer != nil {
		g.timer.Stop()
		g.timer = nil
	}
	sctx := g.ctx
	g.mu.Unlock()
	g.o.UI.Session(&who)
	leave := func() {
		g.mu.Lock()
		defer g.mu.Unlock()
		if g.ctx != sctx || g.active == 0 {
			return
		}
		g.active--
		if g.active == 0 {
			g.timer = time.AfterFunc(g.o.Grace, func() {
				g.mu.Lock()
				if g.ctx != sctx || g.active > 0 {
					g.mu.Unlock()
					return
				}
				g.dropLocked()
			})
		}
	}
	return sctx, leave, nil
}

// seed takes over a yes given to the program this one replaces: it waits for the Assistant of that operator for a while.
func (g *qsGate) seed(op QSOperator, wait time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.ctx, g.cancel = context.WithCancel(context.Background())
	g.op = &op
	sctx := g.ctx
	g.timer = time.AfterFunc(wait, func() {
		g.mu.Lock()
		if g.ctx != sctx || g.active > 0 {
			g.mu.Unlock()
			return
		}
		g.dropLocked()
	})
}

// assistant is the stream of the Assistant behind the question to the person.
func (g *qsGate) assistant(inner StreamFunc) StreamFunc {
	return func(ctx context.Context, params json.RawMessage, sio *StreamIO) error {
		var p struct {
			Session  string      `json:"session"`
			Operator *QSOperator `json:"operator"`
		}
		if err := json.Unmarshal(params, &p); err != nil || p.Operator == nil || p.Operator.ID == 0 {
			return errNotAllowed
		}
		// what the server sends while the person decides waits for the helper
		in := queueInput(ctx, sio.In)
		consent := func(state string) {
			var b frameWriter
			if assist.WriteJSON(&b, assist.TypeConsent, assist.Consent{State: state}) == nil {
				_ = sio.Out(b)
			}
		}
		sctx, leave, err := g.enter(ctx, *p.Operator, func() { consent(assist.ConsentWaiting) })
		if err != nil {
			return err
		}
		defer leave()
		consent(assist.ConsentGranted)
		run, cancel := context.WithCancel(ctx)
		defer cancel()
		defer context.AfterFunc(sctx, cancel)()
		session := p.Session
		if (session == "" || session == "console") && g.o.Session != 0 {
			session = strconv.FormatUint(uint64(g.o.Session), 10) // the screen of the person who started the program
		}
		raw, _ := json.Marshal(map[string]string{"session": session})
		err = inner(run, raw, &StreamIO{In: in, Resize: sio.Resize, Out: sio.Out})
		if sctx.Err() != nil && ctx.Err() == nil {
			return errors.New(assist.ReasonDisconnected)
		}
		return err
	}
}

// frameWriter keeps what was written.
type frameWriter []byte

func (f *frameWriter) Write(p []byte) (int, error) { *f = append(*f, p...); return len(p), nil }

// queueInput takes what comes in at once and hands it on when it is read: the reader of the connection must not wait for a
// person who is deciding.
func queueInput(ctx context.Context, src <-chan []byte) <-chan []byte {
	out := make(chan []byte)
	go func() {
		defer close(out)
		var q [][]byte
		size := 0
		for {
			var send chan<- []byte
			var head []byte
			if len(q) > 0 {
				send, head = out, q[0]
			} else if src == nil {
				return
			}
			select {
			case b, ok := <-src:
				if !ok {
					src = nil
					continue
				}
				if size+len(b) <= 4<<20 {
					q, size = append(q, b), size+len(b)
				}
			case send <- head:
				q, size = q[1:], size-len(head)
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// registry builds what the computer answers to, every part behind the yes of the person.
func (g *qsGate) registry() *Registry {
	r := &Registry{cmds: map[string]CmdFunc{}, streams: map[string]StreamFunc{}, log: g.o.Log, live: map[string]*liveStream{}, nStream: map[string]int{}}
	for name, fn := range g.o.Cmds {
		if qsOpenCmds[name] {
			r.cmds[name] = fn
			continue
		}
		fn := fn
		r.cmds[name] = func(ctx context.Context, params json.RawMessage, dangerous bool) (any, error) {
			sctx := g.allowedCtx()
			if sctx == nil {
				return nil, errNotAllowed
			}
			ctx, cancel := context.WithCancel(ctx)
			defer cancel()
			defer context.AfterFunc(sctx, cancel)()
			return fn(ctx, params, dangerous)
		}
	}
	for name, fn := range g.o.Streams {
		if name == "assistant" {
			r.streams[name] = g.assistant(fn)
			continue
		}
		fn := fn
		r.streams[name] = func(ctx context.Context, params json.RawMessage, sio *StreamIO) error {
			sctx := g.allowedCtx()
			if sctx == nil {
				return errNotAllowed
			}
			ctx, cancel := context.WithCancel(ctx)
			defer cancel()
			defer context.AfterFunc(sctx, cancel)()
			return fn(ctx, params, sio)
		}
	}
	return r
}

// RunQS keeps the program connected until ctx ends (nil) or its file is revoked (ErrRevoked).
func RunQS(ctx context.Context, o QSOptions) error {
	if o.AskTimeout == 0 {
		o.AskTimeout = time.Minute
	}
	if o.Grace == 0 {
		o.Grace = 30 * time.Second
	}
	if o.PingEvery == 0 {
		o.PingEvery = 10 * time.Second
	}
	if o.Log == nil {
		o.Log = slog.New(slog.DiscardHandler)
	}
	if !o.Config.Valid() {
		return errors.New("the configuration of the program is not complete")
	}
	key := o.Key
	if key == nil {
		var err error
		if _, key, err = ed25519.GenerateKey(rand.Reader); err != nil { // the identity of this run
			return err
		}
	}
	if o.ApprovedFor == 0 {
		o.ApprovedFor = 90 * time.Second
	}
	gate := &qsGate{o: o}
	if o.Approved != nil {
		gate.seed(*o.Approved, o.ApprovedFor)
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-o.Disconnect:
				gate.drop()
			}
		}
	}()
	defer gate.drop()
	backoff := minBackoff
	for {
		o.UI.Status(QSConnecting)
		started := time.Now()
		err := qsSession(ctx, o, key, gate)
		gate.drop() // a connection that broke ends what was allowed through it
		switch {
		case errors.Is(err, ErrQSHandover):
			return ErrQSHandover
		case errors.Is(err, ErrRevoked):
			return ErrRevoked
		case ctx.Err() != nil:
			return nil
		}
		o.Log.Warn("disconnected", "err", err)
		wait := min(reconnectPause(backoff, time.Since(started)), 30*time.Second)
		select {
		case <-ctx.Done():
			return nil
		case <-o.Elevate:
			return ErrQSHandover
		case <-time.After(wait):
		}
		backoff = wait * 2
	}
}

func qsSession(ctx context.Context, o QSOptions, key ed25519.PrivateKey, gate *qsGate) error {
	hc := &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, TLSClientConfig: pinnedTLS(o.Config.ServerFP, nil)}}
	h := http.Header{}
	h.Set(protocol.HeaderQSToken, o.Config.Token)
	h.Set(protocol.HeaderQSKey, base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey)))
	dctx, done := context.WithTimeout(ctx, 20*time.Second)
	ws, resp, err := websocket.Dial(dctx, "wss://"+o.Config.Server+"/v1/qs/ws", &websocket.DialOptions{HTTPClient: hc, HTTPHeader: h})
	done()
	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusUnauthorized && resp.Header.Get("X-Linager-Reason") == protocol.ReasonRevoked {
			return ErrRevoked
		}
		return err
	}
	ws.SetReadLimit(1 << 20)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer func() { _ = ws.CloseNow() }()
	reg := gate.registry()
	defer reg.CloseAll()

	var seq uint64
	var sendMu sync.Mutex
	send := func(typ string, payload any) error {
		sendMu.Lock()
		defer sendMu.Unlock()
		seq++
		env, err := protocol.Sign(key, typ, seq, payload)
		if err != nil {
			return err
		}
		b, _ := json.Marshal(env)
		return ws.Write(ctx, websocket.MessageText, b)
	}
	if err := send(protocol.TypeHello, protocol.Hello{AgentVersion: o.Version, OS: helloOS(), Hostname: hostname(),
		Elevated: o.Elevated, User: o.User, Session: o.Session}); err != nil {
		return err
	}
	var guard protocol.SeqGuard
	// the context of a read ends with a close of the connection, so it is not the context of the program: a program that is
	// closed says goodbye first
	rctx, rdone := context.WithCancel(context.WithoutCancel(ctx))
	defer rdone()
	// a normal close when the person closed the program, so the server drops it from the list at once
	defer func() { _ = ws.Close(websocket.StatusNormalClosure, "") }()
	read := func() (*protocol.Envelope, error) {
		t := time.AfterFunc(45*time.Second, rdone) // the server answers every ping
		defer t.Stop()
		_, b, err := ws.Read(rctx)
		if err != nil {
			return nil, err
		}
		var env protocol.Envelope
		if err := json.Unmarshal(b, &env); err != nil {
			return nil, err
		}
		if err := protocol.Verify(ed25519.PublicKey(o.Config.CmdPubkey), &env, time.Now()); err != nil {
			return nil, err
		}
		return &env, guard.Accept(env.Seq)
	}
	hello, err := read()
	if err != nil || hello.Type != protocol.TypeHello {
		return errors.New("no hello from the server (check the date and time of this computer)")
	}
	o.UI.Status(QSOnline)

	errc := make(chan error, 2)
	msgs := make(chan *protocol.Envelope)
	go func() {
		t := time.NewTicker(o.PingEvery)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if err := send(protocol.TypePing, nil); err != nil {
					errc <- err
					return
				}
			}
		}
	}()
	go func() {
		for {
			env, err := read()
			if err != nil {
				errc <- err
				return
			}
			select {
			case msgs <- env:
			case <-ctx.Done():
				return
			}
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-o.Elevate:
			if err := send(protocol.TypeQSElevating, nil); err != nil {
				o.Log.Warn("the server was not told about the switch", "err", err)
			}
			return ErrQSHandover
		case err := <-errc:
			return err
		case env := <-msgs:
			switch env.Type {
			case protocol.TypeQSRevoked:
				return ErrRevoked
			case protocol.TypeCmd:
				var c protocol.Cmd
				if json.Unmarshal(env.Payload, &c) == nil {
					go func() { _ = send(protocol.TypeCmdResult, reg.HandleCmd(ctx, c)) }()
				}
			case protocol.TypeStreamOpen:
				var so protocol.StreamOpen
				if json.Unmarshal(env.Payload, &so) == nil {
					reg.OpenStream(ctx, so, send)
				}
			case protocol.TypeStreamInput:
				var d protocol.StreamData
				if json.Unmarshal(env.Payload, &d) == nil {
					reg.StreamInput(d.SID, d.Data)
				}
			case protocol.TypeStreamResize:
				var rz protocol.StreamResize
				if json.Unmarshal(env.Payload, &rz) == nil {
					reg.StreamResize(rz.SID, rz.Cols, rz.Rows)
				}
			case protocol.TypeStreamClose:
				var sc protocol.StreamClose
				if json.Unmarshal(env.Payload, &sc) == nil {
					reg.StreamClose(sc.SID)
				}
			}
		}
	}
}
