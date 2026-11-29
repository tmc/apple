package main

// deref returns the value pointed to by p, or the zero value if p is nil.
func deref[T any](p *T) T {
	if p != nil {
		return *p
	}
	var zero T
	return zero
}
