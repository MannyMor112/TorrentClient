// Package bitfield provides support for manipulating bits in a []byte.
package bitfield

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math/bits"
)

// NumBytes calculates the number of bytes required to represent a bitfield of `length` bits.
func NumBytes(length uint32) int {
	return int((uint64(length) + 7) / 8)
}

// Bitfield is described in BEP 3.
type Bitfield struct {
	bytes  []byte
	length uint32
}

// New creates a new Bitfield of length bits.
func New(length uint32) *Bitfield {
	return &Bitfield{
		bytes:  make([]byte, NumBytes(length)),
		length: length,
	}
}

// NewBytes returns a new Bitfield from bytes.
// Bytes in b are not copied. Unused bits in last byte are cleared.
// Panics if b is not big enough to hold "length" bits.
func NewBytes(b []byte, length uint32) (*Bitfield, error) {
	requiredBytes := NumBytes(length)
	if len(b) != requiredBytes {
		return nil, errors.New("invalid length")
	}
	if _, mod := divMod32(length); mod != 0 {
		// Clear the unused high bits in the last (incomplete) byte.
		b[len(b)-1] &= ^byte(0xff >> mod)
	}
	return &Bitfield{
		bytes:  b[:requiredBytes],
		length: length,
	}, nil
}

// Copy returns a new copy of Bitfield.
func (b *Bitfield) Copy() *Bitfield {
	b2 := &Bitfield{
		bytes:  make([]byte, len(b.bytes)),
		length: b.length,
	}
	copy(b2.bytes, b.bytes)
	return b2
}

// Bytes returns bytes in b. If you modify the returned slice the bits in b are modified too.
func (b *Bitfield) Bytes() []byte { return b.bytes }

// Len returns the number of bits as given to New.
func (b *Bitfield) Len() uint32 { return b.length }

// Hex returns bytes as string. If not all the bits in last byte are used, they encode as not set.
func (b *Bitfield) Hex() string {
	return hex.EncodeToString(b.bytes)
}

// Set bit i. 0 is the most significant bit. Panics if i >= b.Len().
func (b *Bitfield) Set(i uint32) {
	b.checkIndex(i)
	div, mod := divMod32(i)
	b.bytes[div] |= 1 << (7 - mod)
}

// Clear bit i. 0 is the most significant bit. Panics if i >= b.Len().
func (b *Bitfield) Clear(i uint32) {
	b.checkIndex(i)
	div, mod := divMod32(i)
	b.bytes[div] &= ^(1 << (7 - mod))
}

// Test bit i. 0 is the most significant bit. Panics if i >= b.Len().
func (b *Bitfield) Test(i uint32) bool {
	b.checkIndex(i)
	div, mod := divMod32(i)
	return (b.bytes[div] & (1 << (7 - mod))) > 0
}

// Count returns the count of set bits using hardware popcount on uint64 words.
func (b *Bitfield) Count() uint32 {
	var total uint32
	n := len(b.bytes)
	i := 0
	for ; i+8 <= n; i += 8 {
		total += uint32(bits.OnesCount64(binary.BigEndian.Uint64(b.bytes[i : i+8])))
	}
	for ; i < n; i++ {
		total += uint32(bits.OnesCount8(b.bytes[i]))
	}
	return total
}

// All returns true if all bits are set, false otherwise.
func (b *Bitfield) All() bool {
	if b.length == 0 {
		return true
	}
	fullBytes := int(b.length / 8)
	i := 0
	for ; i+8 <= fullBytes; i += 8 {
		if binary.BigEndian.Uint64(b.bytes[i:i+8]) != ^uint64(0) {
			return false
		}
	}
	for ; i < fullBytes; i++ {
		if b.bytes[i] != 0xff {
			return false
		}
	}
	if mod := b.length % 8; mod != 0 {
		mask := ^byte(0xff >> mod)
		if (b.bytes[fullBytes] & mask) != mask {
			return false
		}
	}
	return true
}

// HasAnyMissingFrom returns true if there exists an index i where !b.Test(i) && other.Test(i).
func (b *Bitfield) HasAnyMissingFrom(other *Bitfield) bool {
	if b == nil || other == nil {
		return false
	}
	n := min(b.length, other.length)
	if n == 0 {
		return false
	}
	fullBytes := int(n / 8)
	i := 0
	for ; i+8 <= fullBytes; i += 8 {
		a := binary.BigEndian.Uint64(b.bytes[i : i+8])
		o := binary.BigEndian.Uint64(other.bytes[i : i+8])
		if (^a)&o != 0 {
			return true
		}
	}
	for ; i < fullBytes; i++ {
		if (^b.bytes[i])&other.bytes[i] != 0 {
			return true
		}
	}
	if mod := n % 8; mod != 0 {
		mask := ^byte(0xff >> mod)
		if (^b.bytes[fullBytes])&other.bytes[fullBytes]&mask != 0 {
			return true
		}
	}
	return false
}

// ForEachSetBit invokes fn for each set bit index in ascending order.
func (b *Bitfield) ForEachSetBit(fn func(uint32)) {
	if b == nil || b.length == 0 {
		return
	}
	fullBytes := int(b.length / 8)
	i := 0
	for ; i+8 <= fullBytes; i += 8 {
		w := binary.BigEndian.Uint64(b.bytes[i : i+8])
		base := uint32(i * 8)
		for w != 0 {
			lz := uint32(bits.LeadingZeros64(w))
			fn(base + lz)
			w &^= uint64(1) << (63 - lz)
		}
	}
	for ; i < fullBytes; i++ {
		v := b.bytes[i]
		base := uint32(i * 8)
		for v != 0 {
			lz := uint32(bits.LeadingZeros8(v))
			fn(base + lz)
			v &^= uint8(1) << (7 - lz)
		}
	}
	if mod := b.length % 8; mod != 0 {
		v := b.bytes[fullBytes] & ^byte(0xff >> mod)
		base := uint32(fullBytes * 8)
		for v != 0 {
			lz := uint32(bits.LeadingZeros8(v))
			fn(base + lz)
			v &^= uint8(1) << (7 - lz)
		}
	}
}

func (b *Bitfield) checkIndex(i uint32) {
	if i >= b.Len() {
		panic("index out of bound")
	}
}

func divMod32(a uint32) (uint32, uint32) { return a / 8, a % 8 }
