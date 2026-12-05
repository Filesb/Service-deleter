package domain

type Catcher interface {
	Start()
	CloserSource()
}

type MakeCatcher interface {
	Make(events Events) (Catcher, error)
}
