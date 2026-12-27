package dynamic

import "errors"

var (
	ErrInvalidCapacity  = errors.New("capacity cannot be negative")
	ErrIndexOutOfBounds = errors.New("index out of bounds")
)

type DynamicArray[T any] struct {
	data []T
}

func New[T any](capacity int) (*DynamicArray[T], error) {
	if capacity < 0 {
		return nil, ErrInvalidCapacity
	}
	return &DynamicArray[T]{
		data: make([]T, 0, capacity),
	}, nil
}

func (a *DynamicArray[T]) Len() int {
	return len(a.data)
}

func (a *DynamicArray[T]) Cap() int {
	return cap(a.data)
}

func (a *DynamicArray[T]) Append(value T) {
	a.data = append(a.data, value)
}

func (a *DynamicArray[T]) Get(index int) (T, error) {
	if index < 0 || index >= a.Len() {
		var zeroValue T
		return zeroValue, ErrIndexOutOfBounds
	}
	return a.data[index], nil
}
