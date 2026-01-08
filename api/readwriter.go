package api

import (
	"bufio"
	"context"
)

type RawReadWriter interface {
	writer
	Read(ctx context.Context, r *bufio.Reader) ([]byte, error)
}

type MsgReadWriter interface {
	writer
	Read(ctx context.Context, r *bufio.Reader) (Message, error)
}

type writer interface {
	Write(ctx context.Context, w *bufio.Writer, msg Message) error
}
