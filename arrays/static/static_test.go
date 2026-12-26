package static

import (
	"testing"
)

func newTestStaticArray(t *testing.T, capacity int) *StaticArray[int] {
	t.Helper()

	array, err := New[int](capacity)

	if err != nil {
		t.Fatalf("Failed to create StaticArray: %v", err)
	}

	return array
}

func TestNewStaticArray(t *testing.T) {
	t.Run("Valid Capacity", func(t *testing.T) {
		array := newTestStaticArray(t, 5)

		if array.Capacity() != 5 {
			t.Errorf("Expected capacity 5, got %d", array.Capacity())
		}

	})

	t.Run("Valid Length", func(t *testing.T) {
		array := newTestStaticArray(t, 5)

		if array.Length() != 0 {
			t.Errorf("Expected length 0, got %d", array.Length())
		}
	})
}

func TestGetAndSetStaticArray(t *testing.T) {
	t.Run("Get Element", func(t *testing.T) {
		array := newTestStaticArray(t, 5)

		err := array.Append(42)

		if err != nil {
			t.Fatalf("Failed to append value: %v", err)
		}

		value, err := array.Get(0)

		if err != nil {
			t.Fatalf("Failed to get value: %v", err)
		}

		if value != 42 {
			t.Errorf("Expected value 42, got %d", value)
		}
	})

	t.Run("Set Element", func(t *testing.T) {
		array := newTestStaticArray(t, 5)

		err := array.Append(42)

		if err != nil {
			t.Fatalf("Failed to append value: %v", err)
		}

		err = array.Set(0, 100)

		if err != nil {
			t.Fatalf("Failed to set value: %v", err)
		}

		value, err := array.Get(0)

		if err != nil {
			t.Fatalf("Failed to get value: %v", err)
		}

		if value != 100 {
			t.Errorf("Expected value 100, got %d", value)
		}
	})

	t.Run("Get Element Out of Bounds", func(t *testing.T) {
		array := newTestStaticArray(t, 5)

		_, err := array.Get(10)

		if err != ErrIndexOutOfBounds {
			t.Errorf("Expected ErrIndexOutOfBounds, got %v", err)
		}
	})
}

func TestAppendStaticArray(t *testing.T) {
	t.Run("Append Element", func(t *testing.T) {
		array := newTestStaticArray(t, 5)

		err := array.Append(42)

		if err != nil {
			t.Fatalf("Failed to append value: %v", err)
		}

		if array.Length() != 1 {
			t.Errorf("Expected length 1, got %d", array.Length())
		}

		value, err := array.Get(0)

		if err != nil {
			t.Fatalf("Failed to get value: %v", err)
		}

		if value != 42 {
			t.Errorf("Expected value 42, got %d", value)
		}
	})

	t.Run("Append Element to Full Array", func(t *testing.T) {
		array := newTestStaticArray(t, 2)

		err := array.Append(1)
		if err != nil {
			t.Fatalf("Failed to append value: %v", err)
		}

		err = array.Append(2)
		if err != nil {
			t.Fatalf("Failed to append value: %v", err)
		}

		err = array.Append(3)

		if err != ErrFullCapacity {
			t.Errorf("Expected ErrFullCapacity, got %v", err)
		}
	})
}

func TestClearStaticArray(t *testing.T) {
	t.Run("Clear Array", func(t *testing.T) {
		array := newTestStaticArray(t, 5)

		err := array.Append(42)

		if err != nil {
			t.Fatalf("Failed to append value: %v", err)
		}

		array.Clear()

		if array.Length() != 0 {
			t.Errorf("Expected length 0 after clear, got %d", array.Length())
		}
	})
}

func TestInsertStaticArray(t *testing.T) {
	t.Run("Index Out of Bounds", func(t *testing.T) {
		array := newTestStaticArray(t, 5)

		err := array.Insert(10, 42)

		if err != ErrIndexOutOfBounds {
			t.Errorf("Expected ErrIndexOutOfBounds, got %v", err)
		}
	})

	t.Run("Insert Element", func(t *testing.T) {
		array := newTestStaticArray(t, 5)

		err := array.Append(10)

		if err != nil {
			t.Fatalf("Failed to append value: %v", err)
		}

		err = array.Append(30)

		if err != nil {
			t.Fatalf("Failed to append value: %v", err)
		}

		err = array.Insert(1, 20)

		if err != nil {
			t.Fatalf("Failed to insert value: %v", err)
		}

		if array.Length() != 3 {
			t.Errorf("Expected length 3 after insert, got %d", array.Length())
		}

		value, err := array.Get(1)

		if err != nil {
			t.Fatalf("Failed to get value: %v", err)
		}

		if value != 20 {
			t.Errorf("Expected value 20 after insert, got %d", value)
		}
	})
}

func TestRemoveStaticArray(t *testing.T) {
	t.Run("Index Out of Bounds", func(t *testing.T) {
		array := newTestStaticArray(t, 5)

		err := array.Remove(10)

		if err != ErrIndexOutOfBounds {
			t.Errorf("Expected ErrIndexOutOfBounds, got %v", err)
		}
	})

	t.Run("Remove element", func(t *testing.T) {
		array := newTestStaticArray(t, 5)
		err := array.Append(10)

		if err != nil {
			t.Fatalf("Failed to append value: %v", err)
		}

		err = array.Append(20)

		if err != nil {
			t.Fatalf("Failed to append value: %v", err)
		}

		err = array.Remove(0)

		if err != nil {
			t.Fatalf("Failed to remove value: %v", err)
		}

		if array.Length() != 1 {
			t.Errorf("Expected length 1 after remove, got %d", array.Length())
		}

		value, err := array.Get(0)

		if err != nil {
			t.Fatalf("Failed to get value: %v", err)
		}

		if value != 20 {
			t.Errorf("Expected value 20 after remove, got %d", value)
		}
	})
}

func TestGenericStaticArray(t *testing.T) {
	t.Run("Generic Type String", func(t *testing.T) {
		array, err := New[string](3)
		if err != nil {
			t.Fatalf("Failed to create StaticArray: %v", err)
		}

		err = array.Append("Hello")
		if err != nil {
			t.Fatalf("Failed to append value: %v", err)
		}

		value, err := array.Get(0)
		if err != nil {
			t.Fatalf("Failed to get value: %v", err)
		}

		if value != "Hello" {
			t.Errorf("Expected value 'Hello', got '%s'", value)
		}
	})
}
