package api

import (
	"github.com/vbardakos/crosstalk/internal/protocol"
)

// var (
// 	Decode = protocol.Decode
// 	Encode = protocol.Encode
// )

import (
	"encoding/json"
	"fmt"
)

func Encode(msg Message) ([]byte, error) {
	wire := protocol.NewEnvelopeVersion()
	msg.marshal(&wire)

	data, err := json.Marshal(wire)

	if err != nil {
		msg := fmt.Sprintf("encode: %s", err.Error())
		return nil, protocol.NewParseError(msg)
	}

	return data, nil
}

func Decode(data []byte) (Message, error) {
	wire := protocol.NewEnvelopeEmpty()

	if err := json.Unmarshal(data, &wire); err != nil {
		msg := fmt.Sprintf("decode: %s", err.Error())
		return nil, protocol.NewParseError(msg).WithData(data)
	}

	if !wire.VersionOk() {
		msg := fmt.Sprintf("decode: jsonrpc version doesn't match: %s", wire.Version)
		return nil, protocol.NewInternalError(msg).WithData(data)
	}

	if !wire.HasID() {
		return protocol.Notification{method: wire.Method, params: wire.Params}, nil
	}

	id, err := parseID(wire.ID)
	if err != nil {
		return nil, err.WithData(data)
	}

	if wire.HasMethod() {
		return protocol.Request{id: id, method: wire.Method, params: wire.Params}, nil
	}

	if wire.HasErr() == wire.HasResult() {
		err := protocol.NewInternalError("decode: invalid message format")
		return nil, err.WithData(data)
	}

	return protocol.Response{
		id:     id,
		result: wire.Result,
		err:    wire.Error,
	}, nil
}
