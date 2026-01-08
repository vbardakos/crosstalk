package rpc

import (
	"context"
	"fmt"
)

type RequestHandler = func(context.Context, Request) (Response, error)
type RequestInterceptor = func(context.Context, Request, RequestHandler) (Response, error)

type NotificationHandler = func(context.Context, Notification) error
type NotificationInterceptor = func(context.Context, Notification, NotificationHandler) error

type Route[T Message] struct {
	Invoke func(context.Context, T) (Response, error)
}

func newRequestRoute(final RequestHandler, iFns ...RequestInterceptor) *Route[Request] {
	h := final
	fn := func(ctx context.Context, req Request) (Response, error) {
		for i := len(iFns) - 1; i >= 0; i-- {
			ic := iFns[i]
			next := h
			h = func(ctx context.Context, req Request) (Response, error) {
				return ic(ctx, req, next)
			}
		}
		return h(ctx, req)
	}
	return &Route[Request]{Invoke: fn}
}

func newNotificationRoute(final NotificationHandler, iFns ...NotificationInterceptor) *Route[Notification] {
	h := final
	fn := func(ctx context.Context, notif Notification) (Response, error) {

		for i := len(iFns) - 1; i >= 0; i-- {
			ic := iFns[i]
			next := h
			h = func(ctx context.Context, notif Notification) error {
				return ic(ctx, notif, next)
			}
		}
		return Response{}, h(ctx, notif)
	}
	return &Route[Notification]{Invoke: fn}
}

func NotifHFunc(context.Context, Notification) error {
	return nil
}

func NotifInter(context.Context, Notification, NotificationHandler) error {
	return nil
}

func writer(m Message) {}

func This() {
	this := func() Notification {
		resp, _ := NewNotification("hello", nil)
		return *resp
	}
	route := newNotificationRoute(NotifHFunc, NotifInter)
	msg, err = route.Invoke(nil, this())
	writer(msg)
}
