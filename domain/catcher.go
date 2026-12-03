package domain

type Catcher interface {
	Start()
}

type MakeCatcher interface {
	Make(events Events) (Catcher, error)
}
