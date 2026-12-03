package main

type Catcher interface {
	Catch()
}

type RedisCatcher struct {
}

func (r RedisCatcher) Catch() {
	//_redis's catcher is here
}
