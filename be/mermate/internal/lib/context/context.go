package context

import (
	stdcontext "context"
)

type contextKey int

const (
	requestIdKey contextKey = iota
	userIdKey
)

type Context interface {
	stdcontext.Context

	SetRequestId(requestId string)
	GetRequestId() string
	SetUserId(userId string)
	GetUserId() string

	Values() map[string]interface{}
}

type context struct {
	stdcontext.Context
}

var _ Context = (*context)(nil)

// FromContext extracts a CustomContext from a standard context.Context
// If the input is already a CustomContext, it's returned directly
// Otherwise, it creates a new CustomContext wrapping the input
func FromContext(ctx stdcontext.Context) Context {
	if ctx == nil {
		ctx = stdcontext.Background()
	}
	if customCtx, ok := ctx.(*context); ok {
		return customCtx
	}
	return &context{
		Context: ctx,
	}
}

func (c *context) SetRequestId(requestId string) {
	c.Context = stdcontext.WithValue(c.Context, requestIdKey, requestId)
}

func (c *context) GetRequestId() string {
	if requestId, ok := c.Value(requestIdKey).(string); ok {
		return requestId
	}
	return ""
}

func (c *context) SetUserId(userId string) {
	c.Context = stdcontext.WithValue(c.Context, userIdKey, userId)
}

func (c *context) GetUserId() string {
	if userId, ok := c.Value(userIdKey).(string); ok {
		return userId
	}
	return ""
}

// Values returns a map of values stored in the context
func (c *context) Values() map[string]interface{} {
	values := make(map[string]interface{})
	if requestId, ok := c.Value(requestIdKey).(string); ok {
		values["request_id"] = requestId
	}
	if userId, ok := c.Value(userIdKey).(string); ok {
		values["user_id"] = userId
	}
	return values
}
