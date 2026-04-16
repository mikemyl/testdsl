package matchers

import "fmt"

// Matcher finds an expected message within a list of actual messages.
// Returns the index of the match.
type Matcher[In any] interface {
	Contains(actual []In, expected In) (index int, err error)
}

// EqualityMatcher matches using a caller-provided comparison function.
type EqualityMatcher[In any] struct {
	equal func(actual, expected In) bool
}

func NewEqualityMatcher[In any](equal func(actual, expected In) bool) *EqualityMatcher[In] {
	return &EqualityMatcher[In]{equal: equal}
}

func (m *EqualityMatcher[In]) Contains(actual []In, expected In) (int, error) {
	for i, a := range actual {
		if m.equal(a, expected) {
			return i, nil
		}
	}

	return -1, fmt.Errorf("expected message not found in %d actual messages", len(actual))
}
