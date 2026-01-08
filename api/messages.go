package api

import (
	"encoding/json"

	"github.com/vbardakos/crosstalk/internal/protocol"
)

type Message = protocol.Message

type Request interface {
	identifier
	Notification
	Respond(result any, err error) (*protocol.Response, error)
}

type Notification interface {
	Message
	Method() string
	Params() json.RawMessage
}

type Response interface {
	Message
	identifier
	Result() json.RawMessage
	Error() error
}

type identifier interface {
	ID() any
}

func NewRequest(method string, params any) (Request, error) {
	return protocol.NewRequest(method, params)
}

func NewNotification(method string, params any) (Notification, error) {
	return protocol.NewNotification(method, params)
}

func NewResponse(id any, res any, err error) (Response, error) {
	return protocol.NewResponse(id, res, err)
}
