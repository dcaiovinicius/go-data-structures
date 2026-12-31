package circular

import "errors"

var (
	ErrInvalidCapacity  = errors.New("capacity must be greater than zero")
	ErrFull             = errors.New("circular array is full")
	ErrEmpty            = errors.New("circular array is empty")
	ErrIndexOutOfBounds = errors.New("index out of bounds")
)

// CircularArray represents a fixed-capacity circular array.
type CircularArray[T any] struct {
	data []T
	head int
	size int
}

// New creates a CircularArray with the specified capacity.
func New[T any](capacity int) (*CircularArray[T], error) {
	if capacity <= 0 {
		return nil, ErrInvalidCapacity
	}

	return &CircularArray[T]{
		data: make([]T, capacity),
	}, nil
}

// Len returns the number of stored elements.
func (a *CircularArray[T]) Len() int {
	return a.size
}

// Cap returns the maximum capacity.
func (a *CircularArray[T]) Cap() int {
	return len(a.data)
}

// IsEmpty reports whether the array contains no elements.
func (a *CircularArray[T]) IsEmpty() bool {
	return a.size == 0
}

// IsFull reports whether the array has reached its capacity.
func (a *CircularArray[T]) IsFull() bool {
	return a.size == len(a.data)
}

// physicalIndex converts a logical index into a physical index.
func (a *CircularArray[T]) physicalIndex(index int) int {
	return (a.head + index) % len(a.data)
}

// Enqueue inserts an element at the back.
func (a *CircularArray[T]) Enqueue(value T) error {
	if a.IsFull() {
		return ErrFull
	}

	tail := a.physicalIndex(a.size)
	a.data[tail] = value
	a.size++

	return nil
}

// Dequeue removes and returns the front element.
func (a *CircularArray[T]) Dequeue() (T, error) {
	var zero T

	if a.IsEmpty() {
		return zero, ErrEmpty
	}

	value := a.data[a.head]

	a.data[a.head] = zero
	a.head = (a.head + 1) % len(a.data)
	a.size--

	return value, nil
}

// Front returns the first element without removing it.
func (a *CircularArray[T]) Front() (T, error) {
	var zero T

	if a.IsEmpty() {
		return zero, ErrEmpty
	}

	return a.data[a.head], nil
}

// Back returns the last element without removing it.
func (a *CircularArray[T]) Back() (T, error) {
	var zero T

	if a.IsEmpty() {
		return zero, ErrEmpty
	}

	index := a.physicalIndex(a.size - 1)
	return a.data[index], nil
}

// Get returns an element by its logical index.
func (a *CircularArray[T]) Get(index int) (T, error) {
	var zero T

	if index < 0 || index >= a.size {
		return zero, ErrIndexOutOfBounds
	}

	return a.data[a.physicalIndex(index)], nil
}

// Clear removes all elements and resets the array.
func (a *CircularArray[T]) Clear() {
	var zero T

	for i := 0; i < a.size; i++ {
		index := a.physicalIndex(i)
		a.data[index] = zero
	}

	a.head = 0
	a.size = 0
}

// Values returns a copy of elements in logical order.
func (a *CircularArray[T]) Values() []T {
	values := make([]T, a.size)

	for i := 0; i < a.size; i++ {
		values[i] = a.data[a.physicalIndex(i)]
	}

	return values
}
