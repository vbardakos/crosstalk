package protocol

import "encoding/json"

const rpcVersion = "2.0"

type envelope struct {
	Version string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *ResponseError  `json:"error,omitempty"`
}

func NewEnvelopeEmpty() envelope {
	return envelope{}
}

func NewEnvelopeVersion() envelope {
	return envelope{Version: rpcVersion}
}

func (e envelope) VersionOk() bool {
	return e.Version == rpcVersion
}

func (e envelope) HasID() bool {
	return e.ID != nil
}

func (e envelope) HasMethod() bool {
	return e.Method != ""
}

func (e envelope) HasErr() bool {
	return e.Error != nil
}

func (e envelope) HasResult() bool {
	return len(e.Result) != 0
}
