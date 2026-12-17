package workspace

import "context"

// Snapshot contains only the final redacted payload. Strings preserve the exact preview.
type Snapshot struct{ Destination, Payload string }

func Transfer(ctx context.Context, s Snapshot, approve func(Snapshot) bool, send func(context.Context, Snapshot) error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if s.Destination == "" || s.Payload == "" || approve == nil || send == nil || !approve(s) {
		return ErrDenied
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return send(ctx, s)
}
