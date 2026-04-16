package testdsl

// Modifier mutates a value in place (e.g., customizing request body fields).
type Modifier[T any] func(obj *T)

// ModifierWithSD mutates a value using supplementary data.
type ModifierWithSD[T, SD any] func(obj *T, sd SD)
