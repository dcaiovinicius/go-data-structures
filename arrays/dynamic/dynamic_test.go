package dynamic

import (
	"errors"
	"testing"
)

func newTestDynamicArray(t *testing.T, capacity int) *DynamicArray[int] {
	t.Helper()

	array, err := New[int](capacity)
	if err != nil {
		t.Fatalf("New(%d) returned unexpected error: %v", capacity, err)
	}

	return array
}

func TestNewDynamicArray(t *testing.T) {
	tests := []struct {
		name     string
		capacity int
		wantErr  error
	}{
		{
			name:     "zero capacity",
			capacity: 0,
		},
		{
			name:     "positive capacity",
			capacity: 10,
		},
		{
			name:     "negative capacity",
			capacity: -1,
			wantErr:  ErrInvalidCapacity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			array, err := New[int](tt.capacity)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("New() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if array != nil {
					t.Fatal("New() returned non-nil array on error")
				}
				return
			}

			if array == nil {
				t.Fatal("New() returned nil array without error")
			}

			if got := array.Len(); got != 0 {
				t.Errorf("Len() = %d, want 0", got)
			}

			if got := array.Cap(); got != tt.capacity {
				t.Errorf("Cap() = %d, want %d", got, tt.capacity)
			}
		})
	}
}

func TestDynamicArrayAppend(t *testing.T) {
	tests := []struct {
		name     string
		capacity int
		values   []int
	}{
		{
			name:     "append single element",
			capacity: 1,
			values:   []int{42},
		},
		{
			name:     "append multiple elements",
			capacity: 5,
			values:   []int{10, 20, 30, 40, 50},
		},
		{
			name:     "append zero values",
			capacity: 2,
			values:   []int{0, 0, 0},
		},
		{
			name:     "append with zero initial capacity",
			capacity: 0,
			values:   []int{1, 2, 3},
		},
		{
			name:     "append beyond initial capacity",
			capacity: 2,
			values:   []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			array := newTestDynamicArray(t, tt.capacity)

			for _, value := range tt.values {
				array.Append(value)
			}

			if got := array.Len(); got != len(tt.values) {
				t.Fatalf("Len() = %d, want %d", got, len(tt.values))
			}

			if array.Cap() < array.Len() {
				t.Fatalf(
					"Cap() = %d, smaller than Len() = %d",
					array.Cap(),
					array.Len(),
				)
			}

			for i, want := range tt.values {
				got, err := array.Get(i)
				if err != nil {
					t.Fatalf("Get(%d) returned unexpected error: %v", i, err)
				}

				if got != want {
					t.Errorf("Get(%d) = %d, want %d", i, got, want)
				}
			}
		})
	}
}

func TestDynamicArrayAppendGrowth(t *testing.T) {
	array := newTestDynamicArray(t, 5)

	initialCapacity := array.Cap()

	for i := 0; i < 100; i++ {
		array.Append(i)
	}

	if array.Cap() <= initialCapacity {
		t.Errorf(
			"Cap() = %d, want greater than initial capacity %d",
			array.Cap(),
			initialCapacity,
		)
	}

	if array.Len() != 100 {
		t.Errorf("Len() = %d, want 100", array.Len())
	}

	if array.Cap() < array.Len() {
		t.Errorf("Cap() = %d, smaller than Len() = %d", array.Cap(), array.Len())
	}
}

func TestDynamicArrayGet(t *testing.T) {
	array := newTestDynamicArray(t, 3)

	values := []int{10, 20, 30}

	for _, value := range values {
		array.Append(value)
	}

	tests := []struct {
		name    string
		index   int
		want    int
		wantErr error
	}{
		{
			name:  "first element",
			index: 0,
			want:  10,
		},
		{
			name:  "middle element",
			index: 1,
			want:  20,
		},
		{
			name:  "last element",
			index: 2,
			want:  30,
		},
		{
			name:    "negative index",
			index:   -1,
			wantErr: ErrIndexOutOfBounds,
		},
		{
			name:    "index equals length",
			index:   3,
			wantErr: ErrIndexOutOfBounds,
		},
		{
			name:    "index greater than length",
			index:   10,
			wantErr: ErrIndexOutOfBounds,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := array.Get(tt.index)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Get(%d) error = %v, want %v", tt.index, err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got != tt.want {
				t.Errorf("Get(%d) = %d, want %d", tt.index, got, tt.want)
			}
		})
	}
}

func TestDynamicArrayGetEmpty(t *testing.T) {
	array := newTestDynamicArray(t, 0)

	_, err := array.Get(0)

	if !errors.Is(err, ErrIndexOutOfBounds) {
		t.Errorf("Get(0) error = %v, want %v", err, ErrIndexOutOfBounds)
	}
}

func TestDynamicArrayAppendPreservesElements(t *testing.T) {
	array := newTestDynamicArray(t, 1)

	const size = 1000

	for i := 0; i < size; i++ {
		array.Append(i)
	}

	for i := 0; i < size; i++ {
		got, err := array.Get(i)
		if err != nil {
			t.Fatalf("Get(%d) returned unexpected error: %v", i, err)
		}

		if got != i {
			t.Errorf("Get(%d) = %d, want %d", i, got, i)
		}
	}
}

func TestDynamicArrayAppendMaintainsInvariants(t *testing.T) {
	array := newTestDynamicArray(t, 0)

	for i := 0; i < 1000; i++ {
		array.Append(i)

		if array.Len() < 0 {
			t.Fatalf("Len() = %d, want non-negative value", array.Len())
		}

		if array.Len() > array.Cap() {
			t.Fatalf(
				"Invalid invariant: Len() = %d, Cap() = %d",
				array.Len(),
				array.Cap(),
			)
		}
	}
}
