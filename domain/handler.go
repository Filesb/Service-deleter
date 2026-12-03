package domain

type Delete interface {
	Deleter(name string) error
}

type MakerDeleter interface {
	Make() (Delete, error)
}
