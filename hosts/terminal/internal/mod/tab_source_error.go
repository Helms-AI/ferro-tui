package mod

// TabSourceError identifies the zero-based input responsible for a failed tab composition.
type TabSourceError struct {
	Index int
	Err   error
}

func (e *TabSourceError) Error() string { return e.Err.Error() }
func (e *TabSourceError) Unwrap() error { return e.Err }
