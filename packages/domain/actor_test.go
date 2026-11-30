package domain

import (
	"context"
	"testing"
)

func TestWithActor_ActorFromContext(t *testing.T) {
	tests := []struct {
		name string
		ctx  context.Context
		want string
	}{
		{
			name: "present actor",
			ctx:  WithActor(context.Background(), "user-123"),
			want: "user-123",
		},
		{
			name: "absent actor",
			ctx:  context.Background(),
			want: "",
		},
		{
			name: "empty actor",
			ctx:  WithActor(context.Background(), ""),
			want: "",
		},
		{
			name: "nil context",
			ctx:  nil,
			want: "",
		},
		{
			name: "overwritten actor",
			ctx:  WithActor(WithActor(context.Background(), "user-1"), "user-2"),
			want: "user-2",
		},
		{
			name: "does not collide with tenant key",
			ctx:  WithTenant(context.Background(), "foundation-1"),
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := ActorFromContext(tt.ctx); got != tt.want {
				t.Fatalf("ActorFromContext() = %q, want %q", got, tt.want)
			}
		})
	}
}
