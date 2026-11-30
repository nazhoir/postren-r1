package domain

import "context"

type actorKey struct{}

// WithActor binds an authenticated actor identifier to ctx.
func WithActor(ctx context.Context, actorID string) context.Context {
	return context.WithValue(ctx, actorKey{}, actorID)
}

// ActorFromContext returns the actor identifier bound by WithActor, or "" when
// no actor is bound or the bound value is empty.
func ActorFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, ok := ctx.Value(actorKey{}).(string)
	if !ok {
		return ""
	}
	return id
}
