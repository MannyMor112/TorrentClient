package piececache

import (
	"errors"
	"testing"
	"time"
)

func listLen(c *Cache) int {
	n := 0
	for cur := c.head; cur != nil; cur = cur.next {
		n++
	}
	return n
}

func TestCache(t *testing.T) {
	c := New(10, time.Minute, 1)
	defer c.Close()

	// Test empty cache
	if len(c.items) != 0 {
		t.FailNow()
	}
	if listLen(c) != 0 {
		t.FailNow()
	}
	if c.size != 0 {
		t.FailNow()
	}

	// Test load item
	var loaded bool
	fooLoader := func() ([]byte, error) {
		loaded = true
		return []byte("bar"), nil
	}
	val, err := c.Get("foo", fooLoader)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded {
		t.FailNow()
	}
	if string(val) != "bar" {
		t.FailNow()
	}
	if len(c.items) != 1 {
		t.FailNow()
	}
	if listLen(c) != 1 {
		t.FailNow()
	}
	if c.size != 3 {
		t.FailNow()
	}

	// Test cached get
	loaded = false
	val, err = c.Get("foo", fooLoader)
	if err != nil {
		t.Fatal(err)
	}
	if loaded {
		t.FailNow()
	}
	if string(val) != "bar" {
		t.FailNow()
	}
	if len(c.items) != 1 {
		t.FailNow()
	}
	if listLen(c) != 1 {
		t.FailNow()
	}
	if c.size != 3 {
		t.FailNow()
	}

	// Test load error
	errLoad := errors.New("load error")
	errLoader := func() ([]byte, error) {
		return nil, errLoad
	}
	_, err = c.Get("foo2", errLoader)
	if err != errLoad {
		t.Fatal(err)
	}
	if len(c.items) != 1 {
		t.FailNow()
	}
	if listLen(c) != 1 {
		t.FailNow()
	}
	if c.size != 3 {
		t.FailNow()
	}

	// Test delete oldest
	loader8 := func() ([]byte, error) {
		return []byte("12345678"), nil
	}
	val, err = c.Get("foo8", loader8)
	if err != nil {
		t.Fatal(err)
	}
	if string(val) != "12345678" {
		t.FailNow()
	}
	if len(c.items) != 1 {
		t.FailNow()
	}
	if listLen(c) != 1 {
		t.FailNow()
	}
	if c.size != 8 {
		t.FailNow()
	}

	// Test oversized item
	oversized := func() ([]byte, error) {
		return []byte("12345678901"), nil
	}
	val, err = c.Get("oversized", oversized)
	if err != nil {
		t.Fatal(err)
	}
	if string(val) != "12345678901" {
		t.FailNow()
	}
	if len(c.items) != 1 {
		t.FailNow()
	}
	if listLen(c) != 1 {
		t.FailNow()
	}
	if c.size != 8 {
		t.FailNow()
	}

	// Test second item
	second := func() ([]byte, error) {
		return []byte("a"), nil
	}
	val, err = c.Get("second", second)
	if err != nil {
		t.Fatal(err)
	}
	if string(val) != "a" {
		t.FailNow()
	}
	if len(c.items) != 2 {
		t.FailNow()
	}
	if listLen(c) != 2 {
		t.FailNow()
	}
	if c.size != 9 {
		t.FailNow()
	}
	if c.tail.key != "foo8" {
		t.FailNow()
	}
	if c.head.key != "second" {
		t.FailNow()
	}

	// Test update access time (moves foo8 to MRU head, leaving second at LRU tail)
	val, err = c.Get("foo8", nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(val) != "12345678" {
		t.FailNow()
	}
	if len(c.items) != 2 {
		t.FailNow()
	}
	if listLen(c) != 2 {
		t.FailNow()
	}
	if c.size != 9 {
		t.FailNow()
	}
	if c.tail.key != "second" {
		t.FailNow()
	}
	if c.head.key != "foo8" {
		t.FailNow()
	}
}

func TestTTL(t *testing.T) {
	const ttl = 100 * time.Millisecond

	c := New(10, ttl, 1)
	defer c.Close()

	var loaded bool
	fooLoader := func() ([]byte, error) {
		loaded = true
		return []byte("bar"), nil
	}
	val, err := c.Get("foo", fooLoader)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded {
		t.FailNow()
	}
	if string(val) != "bar" {
		t.FailNow()
	}

	// Must not load
	loaded = false
	val, err = c.Get("foo", fooLoader)
	if err != nil {
		t.Fatal(err)
	}
	if loaded {
		t.FailNow()
	}
	if string(val) != "bar" {
		t.FailNow()
	}

	// Must load again
	time.Sleep(ttl + 10*time.Millisecond)

	loaded = false
	val, err = c.Get("foo", fooLoader)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded {
		t.FailNow()
	}
	if string(val) != "bar" {
		t.FailNow()
	}
}

func TestClear(t *testing.T) {
	const ttl = 100 * time.Millisecond

	c := New(10, ttl, 1)
	defer c.Close()

	var loaded bool
	fooLoader := func() ([]byte, error) {
		loaded = true
		return []byte("bar"), nil
	}
	val, err := c.Get("foo", fooLoader)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded {
		t.FailNow()
	}
	if string(val) != "bar" {
		t.FailNow()
	}

	c.Clear()

	time.Sleep(ttl + 10*time.Millisecond)
}
