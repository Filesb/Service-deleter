package domain

import "context"

type Catcher interface {
	Start()
	CloserSource()
}

type MakeCatcher interface {
	Make(ctx context.Context, events Events) (Catcher, error)
}
