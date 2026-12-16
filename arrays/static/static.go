package static

import "errors"

var (
	ErrInvalidCapacity  = errors.New("capacity cannot be negative")
	ErrIndexOutOfBounds = errors.New("index out of bounds")
)

type StaticArray[T any] struct {
	data     []T
	length   uint64
	capacity uint64
}

func New[T any](capacity uint64) (*StaticArray[T], error) {
	if capacity == 0 {
		return nil, ErrInvalidCapacity
	}

	return &StaticArray[T]{
		data:     make([]T, capacity),
		length:   0,
		capacity: capacity,
	}, nil
}

func (s *StaticArray[T]) Length() uint64 {
	return s.length
}

func (s *StaticArray[T]) Capacity() uint64 {
	return s.capacity
}

func (s *StaticArray[T]) Get(index uint64) (T, error) {
	if index >= s.length {
		var zeroValue T
		return zeroValue, ErrIndexOutOfBounds
	}
	return s.data[index], nil
}

func (s *StaticArray[T]) Set(index uint64, value T) error {
	if index >= s.length {
		return ErrIndexOutOfBounds
	}
	s.data[index] = value
	return nil
}

func (s *StaticArray[T]) Append(value T) error {
	if s.length >= s.capacity {
		return ErrInvalidCapacity
	}
	s.data[s.length] = value
	s.length++
	return nil
}
