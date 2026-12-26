package static

import (
	"math"
	"testing"
)

func FuzzStaticArrayInsert(f *testing.F) {
	// Seed corpus: valid and invalid inputs.
	f.Add(0, 10)
	f.Add(1, 20)
	f.Add(2, 30)
	f.Add(-1, 40)
	f.Add(5, 50)
	f.Add(math.MinInt, math.MaxInt)
	f.Add(math.MaxInt, math.MinInt)

	f.Fuzz(func(t *testing.T, index int, value int) {
		const capacity = 5

		array, err := New[int](capacity)
		if err != nil {
			t.Fatalf("New(): unexpected error: %v", err)
		}

		// Reference model.
		model := []int{10, 20, 30}

		// Populate the StaticArray.
		for _, v := range model {
			if err := array.Append(v); err != nil {
				t.Fatalf("Append(): unexpected error: %v", err)
			}
		}

		// Execute Insert.
		err = array.Insert(index, value)

		// Validate expected behavior.
		switch {
		case index < 0:
			if err != ErrNegativeIndex {
				t.Fatalf(
					"Insert(%d, %d): expected ErrNegativeIndex, got %v",
					index, value, err,
				)
			}

		case index > len(model):
			if err != ErrIndexOutOfBounds {
				t.Fatalf(
					"Insert(%d, %d): expected ErrIndexOutOfBounds, got %v",
					index, value, err,
				)
			}

		case len(model) >= capacity:
			if err != ErrFullCapacity {
				t.Fatalf(
					"Insert(%d, %d): expected ErrFullCapacity, got %v",
					index, value, err,
				)
			}

		default:
			if err != nil {
				t.Fatalf(
					"Insert(%d, %d): unexpected error: %v",
					index, value, err,
				)
			}

			// Update reference model.
			model = append(model, 0)
			copy(model[index+1:], model[index:])
			model[index] = value
		}

		// Validate length.
		if array.Length() != len(model) {
			t.Fatalf(
				"Length(): got %d, want %d",
				array.Length(), len(model),
			)
		}

		// Validate capacity.
		if array.Capacity() != capacity {
			t.Fatalf(
				"Capacity(): got %d, want %d",
				array.Capacity(), capacity,
			)
		}

		// Validate structural invariants.
		if array.Length() < 0 || array.Length() > array.Capacity() {
			t.Fatalf(
				"Invalid invariant: length=%d, capacity=%d",
				array.Length(), array.Capacity(),
			)
		}

		// Compare StaticArray against reference model.
		for i, expected := range model {
			actual, err := array.Get(i)
			if err != nil {
				t.Fatalf("Get(%d): unexpected error: %v", i, err)
			}

			if actual != expected {
				t.Fatalf(
					"Element mismatch at index %d: got %d, want %d",
					i, actual, expected,
				)
			}
		}
	})
}
