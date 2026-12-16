package agent

import (
	"crypto/ed25519"
	"encoding/json"

	"github.com/coder/websocket"

	"github.com/bolgov0zero/linager/internal/protocol"
)

// wireMessage is the message that carries a payload to the server: a signed envelope, or the binary form for the output of a
// stream the server asked it for.
func wireMessage(key ed25519.PrivateKey, typ string, seq uint64, payload any) (websocket.MessageType, []byte, error) {
	if d, ok := payload.(protocol.BinaryStreamData); ok {
		b, err := protocol.SignStream(key, seq, d.SID, d.Data)
		return websocket.MessageBinary, b, err
	}
	env, err := protocol.Sign(key, typ, seq, payload)
	if err != nil {
		return 0, nil, err
	}
	b, err := json.Marshal(env)
	return websocket.MessageText, b, err
}
