package options

// Option represents an optional value: every Option is either Some and contains a value, or None, and does not.
type Option[T any] struct {
	value *T
}

// IsSome returns true if the Option contains a value.
func (o Option[T]) IsSome() bool {
	return o.value != nil
}

// IsNone returns true if the Option does not contain a value.
func (o Option[T]) IsNone() bool {
	return o.value == nil
}

// Unwrap returns the contained value, or the zero value if None.
func (o Option[T]) Unwrap() T {
	if o.value == nil {
		var nothing T
		return nothing
	}
	return *o.value
}

// UnwrapOr returns the contained value if Some, otherwise failSafe.
func (o Option[T]) UnwrapOr(failSafe T) T {
	if o.value == nil {
		return failSafe
	}
	return *o.value
}

// ValuePtr returns a pointer to the internal value, initializing it if nil.
// Useful for json.Unmarshal.
func (o *Option[T]) ValuePtr() *T {
	if o.value == nil {
		var v T
		o.value = &v
	}
	return o.value
}

// Some creates an Option containing v.
func Some[T any](v T) Option[T] {
	return Option[T]{&v}
}

// None creates an empty Option.
func None[T any]() Option[T] {
	return Option[T]{nil}
}

// UnwrapOrIf returns failSafe when the option is None or equals checkValue.
func UnwrapOrIf[T comparable](o Option[T], checkValue T, failSafe T) T {
	if o.value == nil {
		return failSafe
	}
	if *o.value == checkValue {
		return failSafe
	}
	return *o.value
}
