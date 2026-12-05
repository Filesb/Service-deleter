package domain

type Delete interface {
	Deleter(name string) error
	CloseSource()
}

type MakerDeleter interface {
	Make() (Delete, error)
}
