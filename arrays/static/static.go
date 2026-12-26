package static

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrInvalidCapacity  = errors.New("capacity cannot be negative")
	ErrIndexOutOfBounds = errors.New("index out of bounds")
	ErrFullCapacity     = errors.New("array is full, cannot append new element")
	ErrNegativeIndex    = errors.New("index cannot be negative")
)

type StaticArray[T any] struct {
	data     []T
	length   int
	capacity int
}

func New[T any](capacity int) (*StaticArray[T], error) {
	if capacity == 0 {
		return nil, ErrInvalidCapacity
	}

	return &StaticArray[T]{
		data:     make([]T, capacity),
		length:   0,
		capacity: capacity,
	}, nil
}

// Length returns the current number of elements in the array.
// Time Complexity: O(1)
func (s *StaticArray[T]) Length() int {
	return s.length
}

// Capacity returns the maximum number of elements the array can hold.
// Time Complexity: O(1)
func (s *StaticArray[T]) Capacity() int {
	return s.capacity
}

// Get retrieves the element at the specified index.
// Time Complexity: O(1)
func (s *StaticArray[T]) Get(index int) (T, error) {
	if index < 0 || index >= s.length {
		var zeroValue T
		return zeroValue, ErrIndexOutOfBounds
	}
	return s.data[index], nil
}

// Set updates the element at the specified index with the provided value.
// Time Complexity: O(1)
func (s *StaticArray[T]) Set(index int, value T) error {
	if index < 0 || index >= s.length {
		return ErrIndexOutOfBounds
	}
	s.data[index] = value
	return nil
}

// Append adds an element to the end of the array.
// Returns ErrFullCapacity if the array has reached its maximum capacity.
// Time Complexity: O(1)
// Space Complexity: O(1)
func (s *StaticArray[T]) Append(value T) error {
	if s.length == s.capacity {
		return ErrFullCapacity
	}

	s.data[s.length] = value
	s.length++

	return nil
}

// Insert adds an element at the specified index, shifting subsequent elements to the right.
// Time Complexity: O(n) in the worst case, where n is the number of elements in the array.
func (s *StaticArray[T]) Insert(index int, value T) error {
	if index < 0 {
		return ErrNegativeIndex
	}

	if index > s.length {
		return ErrIndexOutOfBounds
	}

	if s.length >= s.capacity {
		return ErrFullCapacity
	}

	for i := s.length; i > index; i-- {
		s.data[i] = s.data[i-1]
	}
	s.data[index] = value
	s.length++
	return nil
}

// Remove removes the element at the specified index, shifting subsequent elements to the left.
// Time Complexity: O(n) in the worst case, where n is the number of elements in the array.
func (s *StaticArray[T]) Remove(index int) error {
	if index >= s.length {
		return ErrIndexOutOfBounds
	}

	for i := index; i < s.length-1; i++ {
		s.data[i] = s.data[i+1]
	}
	var zeroValue T
	s.data[s.length-1] = zeroValue // Clear the last element
	s.length--
	return nil
}

// Clear sets all elements in the array to their zero value and resets the length.
// Time Complexity: O(n), where n is the number of elements in the array.
func (s *StaticArray[T]) Clear() {
	var zeroValue T
	for i := 0; i < s.length; i++ {
		s.data[i] = zeroValue
	}
	s.length = 0
}

func (s *StaticArray[T]) String() string {
	var builder strings.Builder

	builder.WriteByte('[')

	for i := 0; i < s.length; i++ {
		if i > 0 {
			builder.WriteString(", ")
		}

		fmt.Fprint(&builder, s.data[i])
	}

	builder.WriteByte(']')

	return builder.String()
}
