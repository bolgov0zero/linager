package protocol

import (
	"crypto/ed25519"
	"encoding/binary"
	"errors"
	"fmt"
	"time"
)

// The output of a stream can go from the agent to the server as a binary message instead of an Envelope: the bytes of a picture or of a
// file are then not written out in base64 inside JSON, which made them a third longer. A server asks for it in StreamOpen.Binary; an
// agent of an earlier version does not know the field and sends envelopes.
//
// The message: kind (1 byte), protocol version (1), sequence number (8, big endian), timestamp (8), length of the stream id (1), the id,
// the signature (64), the data. The signature is of everything but itself, and the numbering is the one of the envelopes of the
// connection, so a message cannot be changed, repeated or moved.

const (
	binaryStream = 1
	streamHead   = 19 // up to the id
	streamDomain = "linager-stream\n"
)

// BinaryStreamData is stream data that is to be sent as a binary message.
type BinaryStreamData StreamData

func streamSigned(head, data []byte) []byte {
	out := make([]byte, 0, len(streamDomain)+len(head)+len(data))
	return append(append(append(out, streamDomain...), head...), data...)
}

// SignStream builds the binary message of a piece of stream output.
func SignStream(key ed25519.PrivateKey, seq uint64, sid string, data []byte) ([]byte, error) {
	if len(sid) > 255 {
		return nil, errors.New("stream id is too long")
	}
	b := make([]byte, streamHead, streamHead+len(sid)+ed25519.SignatureSize+len(data))
	b[0], b[1] = binaryStream, byte(Version) //nolint:gosec // a small number
	binary.BigEndian.PutUint64(b[2:], seq)
	binary.BigEndian.PutUint64(b[10:], uint64(time.Now().Unix())) //nolint:gosec // after 1970
	b[18] = byte(len(sid))                                        //nolint:gosec // checked above
	b = append(b, sid...)
	sig := ed25519.Sign(key, streamSigned(b, data))
	return append(append(b, sig...), data...), nil
}

// ParseStream checks the version, the signature and the freshness of a binary message and returns what it carries; the data is a
// part of b.
func ParseStream(pub ed25519.PublicKey, b []byte, now time.Time) (seq uint64, d StreamData, err error) {
	if len(b) < streamHead || b[0] != binaryStream {
		return 0, d, errors.New("bad binary message")
	}
	if v := int(b[1]); v < MinVersion || v > Version {
		return 0, d, fmt.Errorf("unsupported protocol version %d", v)
	}
	end := streamHead + int(b[18])
	if len(b) < end+ed25519.SignatureSize {
		return 0, d, errors.New("bad binary message")
	}
	head, sig, data := b[:end], b[end:end+ed25519.SignatureSize], b[end+ed25519.SignatureSize:]
	if !ed25519.Verify(pub, streamSigned(head, data), sig) {
		return 0, d, errors.New("bad signature")
	}
	age := now.Sub(time.Unix(int64(binary.BigEndian.Uint64(b[10:])), 0)) //nolint:gosec // a time in seconds
	if age > MaxSkew || age < -MaxSkew {
		return 0, d, errors.New("message timestamp out of range")
	}
	return binary.BigEndian.Uint64(b[2:]), StreamData{SID: string(b[streamHead:end]), Data: data}, nil
}
