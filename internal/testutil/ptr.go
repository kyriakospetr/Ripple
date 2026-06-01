// Package testutil provides shared helpers and fakes for tests.
package testutil

// Ptr returns a pointer to value.
func Ptr[T any](value T) *T {
	return &value
}
