package requestcontext

import "context"

type catalogNavigationKey struct{}

// WithCatalogNavigation returns a context carrying whether catalog navigation is enabled.
func WithCatalogNavigation(ctx context.Context, enabled bool) context.Context {
	return context.WithValue(ctx, catalogNavigationKey{}, enabled)
}

// CatalogNavigation reports whether catalog navigation is enabled in a context.
func CatalogNavigation(ctx context.Context) bool {
	enabled, ok := ctx.Value(catalogNavigationKey{}).(bool)
	return !ok || enabled
}
