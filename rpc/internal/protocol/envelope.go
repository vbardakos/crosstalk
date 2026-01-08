package protocol

import "encoding/json"

const rpcVersion = "2.0"

type ID interface{ string | float64 | int64 }

// generic message container
type envelope struct {
	Version string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   json.RawMessage `json:"error,omitempty"`
}

func NewEnvelope() envelope {
	return envelope{}
}

func NewVersionedEnvelope() envelope {
	return envelope{Version: rpcVersion}
}

func (e envelope) VersionOk() bool {
	return e.Version == rpcVersion
}
