package mod

// CompositionSourceError identifies the zero-based input responsible for a failed composition.
type CompositionSourceError struct {
	Index int
	Err   error
}

func (e *CompositionSourceError) Error() string { return e.Err.Error() }
func (e *CompositionSourceError) Unwrap() error { return e.Err }

// TabSourceError preserves the original dashboard contract.
type TabSourceError = CompositionSourceError
