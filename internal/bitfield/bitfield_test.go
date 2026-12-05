package bitfield

import "testing"

func TestNew(t *testing.T) {
	var (
		v   *Bitfield
		buf = []byte{0x0f}
	)

	v, _ = NewBytes(buf, 8)
	if v.Hex() != "0f" {
		t.Errorf("invalid value: %s", v.Hex())
	}

	v, _ = NewBytes(buf, 7)
	if v.Hex() != "0e" {
		t.Errorf("invalid value: %s", v.Hex())
	}

	_, err := NewBytes(buf, 9)
	if err == nil {
		t.Error("expected error but not found")
	}
}

func TestSet(t *testing.T) {
	v := New(10)
	if v.Hex() != "0000" {
		t.Errorf("invalid value: %s", v.Hex())
	}

	v.Set(0)
	if v.Hex() != "8000" {
		t.Errorf("invalid value: %s", v.Hex())
	}

	v.Set(9)
	if v.Hex() != "8040" {
		t.Errorf("invalid value: %s", v.Hex())
	}

	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Error("expected panic but not found")
			}
		}()
		v.Set(10)
	}()
}

func TestClear(t *testing.T) {
	v := New(10)
	v.Set(0)
	v.Set(9)
	v.Clear(0)
	if v.Hex() != "0040" {
		t.Errorf("invalid value: %s", v.Hex())
	}

	if v.Test(2) {
		t.Errorf("test is not correct: %s", v.Hex())
	}

	if !v.Test(9) {
		t.Errorf("test is not correct: %s", v.Hex())
	}
}

func TestCountAllHasAnyMissingAndForEachSetBit(t *testing.T) {
	lengths := []uint32{0, 1, 7, 8, 9, 63, 64, 65, 130, 1000}
	for _, n := range lengths {
		a := New(n)
		b := New(n)
		if a.Count() != 0 {
			t.Fatalf("len=%d expected count 0, got %d", n, a.Count())
		}
		if n > 0 && a.All() {
			t.Fatalf("len=%d empty bitfield must not report All", n)
		}
		if a.HasAnyMissingFrom(b) {
			t.Fatalf("len=%d empty vs empty should not have missing", n)
		}

		var got []uint32
		a.ForEachSetBit(func(i uint32) { got = append(got, i) })
		if len(got) != 0 {
			t.Fatalf("len=%d expected no set bits, got %v", n, got)
		}

		for i := uint32(0); i < n; i++ {
			a.Set(i)
			if a.Count() != i+1 {
				t.Fatalf("len=%d i=%d expected count %d, got %d", n, i, i+1, a.Count())
			}
			if i < n-1 && a.All() {
				t.Fatalf("len=%d i=%d expected All() == false", n, i)
			}
		}
		if !a.All() {
			t.Fatalf("len=%d expected All() == true", n)
		}

		got = got[:0]
		a.ForEachSetBit(func(i uint32) { got = append(got, i) })
		if uint32(len(got)) != n {
			t.Fatalf("len=%d expected %d bits from ForEachSetBit, got %d", n, n, len(got))
		}
		for i := uint32(0); i < n; i++ {
			if got[i] != i {
				t.Fatalf("len=%d index %d got %d", n, i, got[i])
			}
		}

		if n > 0 {
			// b missing from a -> false when a has everything
			if a.HasAnyMissingFrom(b) {
				t.Fatalf("len=%d a has all, should not miss from empty b", n)
			}
			// set last bit on b, clear it on a
			b.Set(n - 1)
			a.Clear(n - 1)
			if a.All() {
				t.Fatalf("len=%d cleared last bit, All() should be false", n)
			}
			if !a.HasAnyMissingFrom(b) {
				t.Fatalf("len=%d expected HasAnyMissingFrom == true at bit %d", n, n-1)
			}
			// clearing bit on b too -> false again
			b.Clear(n - 1)
			if a.HasAnyMissingFrom(b) {
				t.Fatalf("len=%d expected HasAnyMissingFrom == false", n)
			}
		}
	}

	if (*Bitfield)(nil).HasAnyMissingFrom(New(8)) {
		t.Fatal("nil receiver must return false")
	}
	if New(8).HasAnyMissingFrom(nil) {
		t.Fatal("nil other must return false")
	}
}
