package requestcontext

import "context"

type requestIDKey struct{}

// WithRequestID returns a context carrying the request identifier.
func WithRequestID(
	ctx context.Context,
	requestID string,
) context.Context {
	return context.WithValue(ctx, requestIDKey{}, requestID)
}

// RequestID returns the request identifier stored in a context, if any.
func RequestID(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDKey{}).(string)
	return requestID
}
