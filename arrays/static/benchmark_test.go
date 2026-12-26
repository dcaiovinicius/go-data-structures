package static

import "testing"

var benchmarkInt int

func BenchmarkStaticArray(b *testing.B) {
	b.Run("Get", func(b *testing.B) {
		array, _ := New[int](1000)

		for i := 0; i < 1000; i++ {
			_ = array.Append(i)
		}

		b.ReportAllocs()
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			value, _ := array.Get(i % 1000)
			benchmarkInt = value
		}
	})

	b.Run("Set", func(b *testing.B) {
		array, _ := New[int](1000)

		for i := 0; i < 1000; i++ {
			_ = array.Append(i)
		}

		b.ReportAllocs()
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			_ = array.Set(i%1000, i)
		}
	})

	b.Run("Append", func(b *testing.B) {
		array, _ := New[int](b.N)

		b.ReportAllocs()
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			_ = array.Append(i)
		}
	})

	b.Run("Insert", func(b *testing.B) {
		array, _ := New[int](b.N)

		b.ReportAllocs()
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			_ = array.Insert(0, i)
		}
	})

	b.Run("Remove", func(b *testing.B) {
		array, _ := New[int](b.N)

		for i := 0; i < b.N; i++ {
			_ = array.Append(i)
		}

		b.ReportAllocs()
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			_ = array.Remove(array.Length() - 1)
		}
	})

	b.Run("Clear", func(b *testing.B) {
		array, _ := New[int](1000)

		b.ReportAllocs()
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			for j := 0; j < 1000; j++ {
				_ = array.Append(j)
			}

			array.Clear()
		}
	})
}
