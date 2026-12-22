package requestcontext

import "context"

type gtmContainerIDKey struct{}

// WithGTMContainerID returns a context carrying the Google Tag Manager container ID.
func WithGTMContainerID(ctx context.Context, containerID string) context.Context {
	return context.WithValue(ctx, gtmContainerIDKey{}, containerID)
}

// GTMContainerID returns the Google Tag Manager container ID stored in a context, if any.
func GTMContainerID(ctx context.Context) string {
	containerID, _ := ctx.Value(gtmContainerIDKey{}).(string)
	return containerID
}
