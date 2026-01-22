package pokecache

import (
	"testing"
	"time"
)

func TestCacheAddGetAndReap(t *testing.T) {
	interval := 25 * time.Millisecond
	c := NewCache(interval)

	key := "https://example.com/resource"
	val := []byte("hello")

	c.Add(key, val)

	got, ok := c.Get(key)
	if !ok {
		t.Fatalf("expected key to be present")
	}
	if string(got) != string(val) {
		t.Fatalf("expected %q, got %q", string(val), string(got))
	}

	// Wait long enough for at least one reaper tick to run.
	time.Sleep(3 * interval)

	_, ok = c.Get(key)
	if ok {
		t.Fatalf("expected key to be reaped")
	}
}
