package testdsl

// DslWrapper provides BDD-style fluent API for test readability.
type DslWrapper[T any] struct {
	actors T
}

func NewDslWrapper[T any](actors T) *DslWrapper[T] {
	return &DslWrapper[T]{actors: actors}
}

func (d *DslWrapper[T]) Given() T { return d.actors }

func (d *DslWrapper[T]) When() T { return d.actors }

func (d *DslWrapper[T]) Then() T { return d.actors }

func (d *DslWrapper[T]) And() T { return d.actors }
