package circular

import (
	"errors"
	"reflect"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name     string
		capacity int
		wantErr  error
	}{
		{"valid capacity", 5, nil},
		{"zero capacity", 0, ErrInvalidCapacity},
		{"negative capacity", -1, ErrInvalidCapacity},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			array, err := New[int](tt.capacity)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}

			if err == nil && array.Cap() != tt.capacity {
				t.Errorf("Cap() = %d, want %d", array.Cap(), tt.capacity)
			}
		})
	}
}

func TestEnqueueAndDequeue(t *testing.T) {
	array, _ := New[int](3)

	for _, value := range []int{10, 20, 30} {
		if err := array.Enqueue(value); err != nil {
			t.Fatal(err)
		}
	}

	if !array.IsFull() {
		t.Fatal("expected array to be full")
	}

	for _, want := range []int{10, 20, 30} {
		got, err := array.Dequeue()
		if err != nil {
			t.Fatal(err)
		}

		if got != want {
			t.Errorf("Dequeue() = %d, want %d", got, want)
		}
	}

	if !array.IsEmpty() {
		t.Fatal("expected array to be empty")
	}
}

func TestEnqueueFull(t *testing.T) {
	array, _ := New[int](2)

	_ = array.Enqueue(10)
	_ = array.Enqueue(20)

	err := array.Enqueue(30)

	if !errors.Is(err, ErrFull) {
		t.Fatalf("error = %v, want %v", err, ErrFull)
	}
}

func TestDequeueEmpty(t *testing.T) {
	array, _ := New[int](2)

	_, err := array.Dequeue()

	if !errors.Is(err, ErrEmpty) {
		t.Fatalf("error = %v, want %v", err, ErrEmpty)
	}
}

func TestWrapAround(t *testing.T) {
	array, _ := New[int](3)

	_ = array.Enqueue(10)
	_ = array.Enqueue(20)
	_ = array.Enqueue(30)

	_, _ = array.Dequeue()
	_, _ = array.Dequeue()

	_ = array.Enqueue(40)
	_ = array.Enqueue(50)

	want := []int{30, 40, 50}
	got := array.Values()

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Values() = %v, want %v", got, want)
	}
}

func TestFrontAndBack(t *testing.T) {
	array, _ := New[int](3)

	_ = array.Enqueue(10)
	_ = array.Enqueue(20)
	_ = array.Enqueue(30)

	front, err := array.Front()
	if err != nil || front != 10 {
		t.Errorf("Front() = %d, error = %v", front, err)
	}

	back, err := array.Back()
	if err != nil || back != 30 {
		t.Errorf("Back() = %d, error = %v", back, err)
	}
}

func TestGet(t *testing.T) {
	array, _ := New[int](3)

	_ = array.Enqueue(10)
	_ = array.Enqueue(20)
	_ = array.Enqueue(30)
	_, _ = array.Dequeue()

	got, err := array.Get(1)
	if err != nil {
		t.Fatal(err)
	}

	if got != 30 {
		t.Errorf("Get(1) = %d, want 30", got)
	}
}

func TestGetInvalidIndex(t *testing.T) {
	array, _ := New[int](3)

	_, err := array.Get(-1)

	if !errors.Is(err, ErrIndexOutOfBounds) {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestClear(t *testing.T) {
	array, _ := New[int](3)

	_ = array.Enqueue(10)
	_ = array.Enqueue(20)

	array.Clear()

	if !array.IsEmpty() {
		t.Error("expected empty array")
	}

	if array.Cap() != 3 {
		t.Errorf("Cap() = %d, want 3", array.Cap())
	}
}

func TestValuesReturnsCopy(t *testing.T) {
	array, _ := New[int](2)
	_ = array.Enqueue(10)

	values := array.Values()
	values[0] = 99

	got, _ := array.Front()

	if got != 10 {
		t.Errorf("Front() = %d, want 10", got)
	}
}
