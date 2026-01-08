package protocol

import "encoding/json"

type Message interface {
	marshal(*envelope)
}

// https://microsoft.github.io/language-server-protocol/specifications/lsp/3.17/specification/#requestMessage
type Request struct {
	id     rID
	method string
	params json.RawMessage
}

// https://microsoft.github.io/language-server-protocol/specifications/lsp/3.17/specification/#notificationMessage
type Notification struct {
	method string
	params json.RawMessage
}

// https://microsoft.github.io/language-server-protocol/specifications/lsp/3.17/specification/#responseMessage
type Response struct {
	id     rID
	result json.RawMessage
	err    error
}

func NewRequest(method string, params any) (*Request, error) {
	p, err := marshalRawMessage(params)
	id := GenerateID()
	return &Request{id: id, method: method, params: p}, err
}

func NewResponse(id any, result any, err error) (*Response, error) {
	rid, ierr := parseID(id)
	if ierr != nil {
		return nil, ierr
	}

	r, merr := marshalRawMessage(result)
	if merr != nil {
		return nil, merr
	}

	return &Response{id: rid, result: r, err: err}, merr
}

func NewNotification(method string, params any) (*Notification, error) {
	ps, err := marshalRawMessage(params)
	return &Notification{method: method, params: ps}, err
}

func (r Request) ID() any {
	return r.id.Value()
}

func (r Request) Method() string {
	return r.method
}

func (r Request) Params() json.RawMessage {
	return r.params
}

func (r *Request) Respond(res any, err error) (*Response, error) {
	mres, merr := marshalRawMessage(res)
	return &Response{id: r.id, result: mres, err: err}, merr
}

func (r Request) marshal(wire *envelope) {
	wire.ID = r.id.Value()
	wire.Method = r.method
	wire.Params = r.params
}

func (r Response) ID() any {
	return r.id.Value()
}

func (r Response) Result() json.RawMessage {
	return r.result
}

func (r Response) Error() error {
	return r.err
}

func (r Response) marshal(wire *envelope) {
	wire.ID = r.id.Value()
	wire.Result = r.result
	// wire.Error = r.err
}

func (n Notification) Method() string {
	return n.method
}

func (n Notification) Params() json.RawMessage {
	return n.params
}

func (n Notification) marshal(wire *envelope) {
	wire.Method = n.method
	wire.Params = n.params
}

func marshalRawMessage(value any) (json.RawMessage, error) {
	if value == nil {
		return nil, nil
	}

	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}

	return json.RawMessage(data), nil
}
