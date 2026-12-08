package agent

import (
	"cmp"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"github.com/bolgov0zero/linager/internal/assist"
	"github.com/bolgov0zero/linager/internal/protocol"
	"github.com/bolgov0zero/linager/internal/qsfile"
)

// Quick Support: the connection of the program a person starts to be helped once. It speaks the protocol of an agent, with a key
// made for this run and nothing written to the computer, and it does nothing before the person allowed it: the operator who opens
// the Assistant is named in a question on the screen, and only after a yes do the screen, the keys and the task manager answer.
// The terminal and the files are there only when the person switched them on before the start, and even then the program asks once
// more when the operator first wants them. It works with the rights of the person and shows their session of Windows only. These
// rules are kept here, on the computer, whatever the server asks.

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
	// AskFiles asks the person to let the operator who is connected open the terminal and the files.
	AskFiles(ctx context.Context, op QSOperator) bool
	// Session says who is allowed now; nil: nobody.
	Session(op *QSOperator)
}

// QSOptions configure a Quick Support connection.
type QSOptions struct {
	Config  qsfile.Config
	Version string
	User    string
	// Host and OS are the name and the system the computer is listed with; empty: what the computer says of itself. A phone
	// has no host name of its own, so its program gives them.
	Host, OS string
	// Session is the session of Windows of the window: the only one the operator is shown.
	Session uint32
	// FilesTerminal is the switch of the person: without it there is no terminal and no files, whatever is asked.
	FilesTerminal bool
	UI            QSUI
	// Disconnect carries the wish of the person to end the connection.
	Disconnect <-chan struct{}
	// Cmds and Streams are what the computer can do (QSPlatform on Windows).
	Cmds    map[string]CmdFunc
	Streams map[string]StreamFunc
	Log     *slog.Logger

	AskTimeout time.Duration // default 60 s
	Grace      time.Duration // how long a yes stays after the Assistant closed, default 30 s
	PingEvery  time.Duration // default 10 s
	AskPause   time.Duration // after a no to the terminal and the files the next asking is refused at once, default 10 s
}

// qsAccessCmd is how the server asks for the terminal and the files.
const qsAccessCmd = "qs.access"

// qsReleaseCmd is how the server says what became of the operator's side of the Assistant. Closed: the yes ends at once.
// Lost, or moved to another window: it stays for the few seconds the server names, instead of the grace that covers a
// connection the computer itself broke off.
const qsReleaseCmd = "qs.release"

// qsFilesPart reports whether a command or a stream belongs to the terminal and the files.
func qsFilesPart(name string) bool { return name == "terminal" || strings.HasPrefix(name, "files.") }

var (
	errNotAllowed = errors.New("the person at the computer has not allowed this connection")
	errFilesOff   = errors.New("the person at the computer has not allowed the terminal and the files")
)

// qsGate keeps what the person allowed.
type qsGate struct {
	o QSOptions

	mu     sync.Mutex
	op     *QSOperator // who is allowed
	active int         // open Assistants of that operator
	asking bool
	timer  *time.Timer
	// files: the person allowed the terminal and the files to the operator of this yes
	files    bool
	deniedAt time.Time
	conn     string // the mark of the last Assistant that was let in
	// resume is the mark of the window of that Assistant: only it comes back without a question. moved: it went to another
	// window, whose mark is not known yet. after: how long the yes stays when that Assistant ends (0: the grace).
	resume string
	moved  bool
	after  time.Duration
	// filesAsking is read by the input of the Assistant without the lock
	filesAsking atomic.Bool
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
	g.files, g.deniedAt, g.conn = false, time.Time{}, ""
	g.resume, g.moved, g.after = "", false, 0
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

// enter allows an Assistant of the operator, asking the person when there is no yes for them. resume is the mark of the window
// of the operator: a yes that was given to another window is not taken over. The returned context ends when the yes is taken
// back; leave must be called when the Assistant closes.
func (g *qsGate) enter(ctx context.Context, op QSOperator, resume string, waiting func()) (context.Context, func(), error) {
	g.mu.Lock()
	if g.asking || (g.op != nil && g.op.ID != op.ID && g.active > 0) {
		g.mu.Unlock()
		return nil, nil, errBusy
	}
	// the yes of someone else, or of another window of this operator: it ends, the new one asks
	if g.op != nil && (g.op.ID != op.ID || !g.moved && g.resume != resume) {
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
	g.resume, g.moved, g.after = resume, false, 0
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
			stay := g.o.Grace
			if g.after > 0 {
				stay = g.after
			}
			g.expireLocked(sctx, stay)
		}
	}
	return sctx, leave, nil
}

// expireLocked ends the yes of sctx after d, unless an Assistant holds it by then (the lock is held).
func (g *qsGate) expireLocked(sctx context.Context, d time.Duration) {
	if g.timer != nil {
		g.timer.Stop()
	}
	g.timer = time.AfterFunc(d, func() {
		g.mu.Lock()
		if g.ctx != sctx || g.active > 0 {
			g.mu.Unlock()
			return
		}
		g.dropLocked()
	})
}

// filesCtx is the context of a yes that covers the terminal and the files, or nil.
func (g *qsGate) filesCtx() context.Context {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.op == nil || !g.files {
		return nil
	}
	return g.ctx
}

// access asks the person to let the operator who is connected open the terminal and the files: one yes for both, for as long as
// the yes to the connection lasts.
func (g *qsGate) access(ctx context.Context, params json.RawMessage, _ bool) (any, error) {
	var p struct {
		Operator *QSOperator `json:"operator"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.Operator == nil || p.Operator.ID == 0 {
		return nil, errNotAllowed
	}
	answer := func(ok bool) (any, error) { return map[string]bool{"allowed": ok}, nil }
	g.mu.Lock()
	switch {
	case g.op == nil || g.op.ID != p.Operator.ID:
		g.mu.Unlock()
		return nil, errNotAllowed
	case g.files:
		g.mu.Unlock()
		return answer(true)
	case g.asking || g.filesAsking.Load():
		g.mu.Unlock()
		return nil, errBusy
	case !g.deniedAt.IsZero() && time.Since(g.deniedAt) < g.o.AskPause:
		g.mu.Unlock()
		return answer(false)
	}
	sctx, who := g.ctx, *g.op
	// set before the question is on the screen: from here on the operator's own mouse and keys press nothing
	g.filesAsking.Store(true)
	g.mu.Unlock()
	actx, done := context.WithTimeout(sctx, g.o.AskTimeout)
	stop := context.AfterFunc(ctx, done)
	ok := g.o.UI.AskFiles(actx, who)
	stop()
	done()
	g.mu.Lock()
	defer g.mu.Unlock()
	g.filesAsking.Store(false)
	if g.ctx != sctx || ctx.Err() != nil { // the connection ended while the person was deciding
		return nil, errNotAllowed
	}
	if !ok {
		g.deniedAt = time.Now()
		return answer(false)
	}
	g.files = true
	return answer(true)
}

// release hears what became of the operator's side of the Assistant that carried this mark. A newer Assistant is left alone.
func (g *qsGate) release(_ context.Context, params json.RawMessage, _ bool) (any, error) {
	var p struct {
		Operator *QSOperator `json:"operator"`
		Conn     string      `json:"conn"`
		AfterMS  int         `json:"after_ms"`
		Moved    bool        `json:"moved"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.Operator == nil || p.Conn == "" {
		return nil, errNotAllowed
	}
	g.mu.Lock()
	if g.op == nil || g.op.ID != p.Operator.ID || g.conn != p.Conn {
		g.mu.Unlock()
		return map[string]bool{"released": false}, nil
	}
	after := time.Duration(p.AfterMS) * time.Millisecond
	if after <= 0 { // closed by the operator
		g.dropLocked()
		return map[string]bool{"released": true}, nil
	}
	defer g.mu.Unlock()
	g.after, g.moved = min(after, g.o.Grace), p.Moved
	if g.active == 0 {
		g.expireLocked(g.ctx, g.after)
	}
	return map[string]bool{"released": true}, nil
}

// guardInput hands the input of the operator on. While the person is asked about the terminal and the files, only the releases
// of buttons and keys pass: otherwise the operator, who moves the mouse of this computer, could answer the question.
func (g *qsGate) guardInput(ctx context.Context, src <-chan []byte) <-chan []byte {
	out := make(chan []byte)
	go func() {
		defer close(out)
		var re assist.Reassembler
		for {
			var b []byte
			var ok bool
			select {
			case b, ok = <-src:
			case <-ctx.Done():
				return
			}
			if !ok {
				return
			}
			frames, err := re.Push(b)
			if err != nil {
				return
			}
			var pass []byte
			for _, f := range frames {
				if f.Type == assist.TypeInput && g.filesAsking.Load() {
					in, err := assist.ParseInput(f.Data)
					if err != nil || in.Down || (in.T != assist.InBtn && in.T != assist.InKey) {
						continue
					}
				}
				pass = assist.AppendFrame(pass, f.Type, f.Data)
			}
			if len(pass) == 0 {
				continue
			}
			select {
			case out <- pass:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// assistant is the stream of the Assistant behind the question to the person.
func (g *qsGate) assistant(inner StreamFunc) StreamFunc {
	return func(ctx context.Context, params json.RawMessage, sio *StreamIO) error {
		var p struct {
			Operator *QSOperator `json:"operator"`
			Conn     string      `json:"conn"`
			Resume   string      `json:"resume"`
		}
		if err := json.Unmarshal(params, &p); err != nil || p.Operator == nil || p.Operator.ID == 0 {
			return errNotAllowed
		}
		// what the server sends while the person decides waits for the helper
		queued := queueInput(ctx, sio.In)
		consent := func(state string) {
			var b frameWriter
			if assist.WriteJSON(&b, assist.TypeConsent, assist.Consent{State: state}) == nil {
				_ = sio.Out(b)
			}
		}
		sctx, leave, err := g.enter(ctx, *p.Operator, p.Resume, func() { consent(assist.ConsentWaiting) })
		if err != nil {
			return err
		}
		defer leave()
		g.mu.Lock()
		if g.ctx == sctx {
			g.conn = p.Conn
		}
		g.mu.Unlock()
		consent(assist.ConsentGranted)
		run, cancel := context.WithCancel(ctx)
		defer cancel()
		defer context.AfterFunc(sctx, cancel)()
		// the screen of the person who started the program, whatever session was asked for
		session := "console"
		if g.o.Session != 0 {
			session = strconv.FormatUint(uint64(g.o.Session), 10)
		}
		raw, _ := json.Marshal(map[string]string{"session": session})
		err = inner(run, raw, &StreamIO{In: g.guardInput(run, queued), Resize: sio.Resize, Out: sio.Out})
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

// registry builds what the computer answers to, every part behind the yes of the person. Without the switch of the person the
// terminal and the files are not there at all.
func (g *qsGate) registry() *Registry {
	r := &Registry{cmds: map[string]CmdFunc{}, streams: map[string]StreamFunc{}, log: g.o.Log, live: map[string]*liveStream{}, nStream: map[string]int{}}
	// the yes a part needs
	yes := func(name string) (context.Context, error) {
		if qsFilesPart(name) {
			if sctx := g.filesCtx(); sctx != nil {
				return sctx, nil
			}
			return nil, errFilesOff
		}
		if sctx := g.allowedCtx(); sctx != nil {
			return sctx, nil
		}
		return nil, errNotAllowed
	}
	for name, fn := range g.o.Cmds {
		if qsFilesPart(name) && !g.o.FilesTerminal {
			continue
		}
		name, fn := name, fn
		r.cmds[name] = func(ctx context.Context, params json.RawMessage, dangerous bool) (any, error) {
			sctx, err := yes(name)
			if err != nil {
				return nil, err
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
		if qsFilesPart(name) && !g.o.FilesTerminal {
			continue
		}
		name, fn := name, fn
		r.streams[name] = func(ctx context.Context, params json.RawMessage, sio *StreamIO) error {
			sctx, err := yes(name)
			if err != nil {
				return err
			}
			ctx, cancel := context.WithCancel(ctx)
			defer cancel()
			defer context.AfterFunc(sctx, cancel)()
			return fn(ctx, params, sio)
		}
	}
	r.cmds[qsReleaseCmd] = g.release
	if g.o.FilesTerminal {
		r.cmds[qsAccessCmd] = g.access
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
	_, key, err := ed25519.GenerateKey(rand.Reader) // the identity of this run
	if err != nil {
		return err
	}
	if o.AskPause == 0 {
		o.AskPause = 10 * time.Second
	}
	gate := &qsGate{o: o}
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
	if err := send(protocol.TypeHello, protocol.Hello{AgentVersion: o.Version, OS: cmp.Or(o.OS, helloOS()), Hostname: cmp.Or(o.Host, hostname()),
		User: o.User, Session: o.Session, FilesTerminal: o.FilesTerminal}); err != nil {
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
