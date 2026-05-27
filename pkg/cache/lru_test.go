package cache

import (
	"fmt"
	"sync"
	"testing"
)

type testValue string

func (v testValue) Len() int {
	return len(v)
}

func TestNewLRU(t *testing.T) {
	lru := NewLRU[string, testValue](100, nil)
	if lru.Len() != 0 {
		t.Fatalf("expected 0, got %d", lru.Len())
	}
}

func TestAdd_Get(t *testing.T) {
	lru := NewLRU[string, testValue](100, nil)
	lru.Add("key1", "value1")
	v, ok := lru.Get("key1")
	if !ok {
		t.Fatal("expected ok=true")
	}
	if v != "value1" {
		t.Fatalf("expected value1, got %v", v)
	}
}

func TestGet_Missing(t *testing.T) {
	lru := NewLRU[string, testValue](100, nil)
	_, ok := lru.Get("nonexistent")
	if ok {
		t.Fatal("expected ok=false")
	}
}

func TestAdd_Update(t *testing.T) {
	lru := NewLRU[string, testValue](100, nil)
	lru.Add("key1", "v1")
	lru.Add("key1", "v2")
	v, ok := lru.Get("key1")
	if !ok {
		t.Fatal("expected ok=true")
	}
	if v != "v2" {
		t.Fatalf("expected v2, got %v", v)
	}
	if lru.Len() != 1 {
		t.Fatalf("expected len 1, got %d", lru.Len())
	}
}

func TestAdd_Evict(t *testing.T) {
	evicted := make(map[string]testValue)
	lru := NewLRU[string, testValue](10, func(key string, value testValue) {
		evicted[key] = value
	})
	lru.Add("a", "123456")
	lru.Add("b", "123456")
	if _, ok := lru.Get("a"); ok {
		t.Fatal("expected a to be evicted")
	}
	if v, ok := lru.Get("b"); !ok || v != "123456" {
		t.Fatal("expected b to exist")
	}
	if len(evicted) != 1 {
		t.Fatalf("expected 1 eviction, got %d", len(evicted))
	}
}

func TestGet_MoveToFront(t *testing.T) {
	lru := NewLRU[string, testValue](22, nil)
	lru.Add("a", "1111111")
	lru.Add("b", "1111111")
	lru.Add("c", "1111111")
	lru.Get("a")
	lru.Add("d", "1111111")
	if _, ok := lru.Get("b"); ok {
		t.Fatal("expected b to be evicted (a was used recently)")
	}
	if v, ok := lru.Get("c"); !ok || v != "1111111" {
		t.Fatal("expected c to exist")
	}
	if v, ok := lru.Get("a"); !ok || v != "1111111" {
		t.Fatal("expected a to exist")
	}
	if v, ok := lru.Get("d"); !ok || v != "1111111" {
		t.Fatal("expected d to exist")
	}
}

func TestRemove_Existing(t *testing.T) {
	lru := NewLRU[string, testValue](100, nil)
	lru.Add("key1", "value1")
	ok := lru.Remove("key1")
	if !ok {
		t.Fatal("expected ok=true")
	}
	if lru.Len() != 0 {
		t.Fatalf("expected len 0, got %d", lru.Len())
	}
	if _, ok := lru.Get("key1"); ok {
		t.Fatal("expected key1 to be removed")
	}
}

func TestRemove_Missing(t *testing.T) {
	lru := NewLRU[string, testValue](100, nil)
	ok := lru.Remove("nonexistent")
	if ok {
		t.Fatal("expected ok=false")
	}
}

func TestLen(t *testing.T) {
	lru := NewLRU[string, testValue](100, nil)
	if lru.Len() != 0 {
		t.Fatalf("expected 0, got %d", lru.Len())
	}
	lru.Add("a", "1")
	if lru.Len() != 1 {
		t.Fatalf("expected 1, got %d", lru.Len())
	}
	lru.Add("b", "2")
	if lru.Len() != 2 {
		t.Fatalf("expected 2, got %d", lru.Len())
	}
	lru.Remove("a")
	if lru.Len() != 1 {
		t.Fatalf("expected 1, got %d", lru.Len())
	}
}

func TestClear(t *testing.T) {
	lru := NewLRU[string, testValue](100, nil)
	lru.Add("a", "1")
	lru.Add("b", "2")
	lru.Clear()
	if lru.Len() != 0 {
		t.Fatalf("expected 0, got %d", lru.Len())
	}
	if _, ok := lru.Get("a"); ok {
		t.Fatal("expected a to be cleared")
	}
	if _, ok := lru.Get("b"); ok {
		t.Fatal("expected b to be cleared")
	}
}

func TestOnEvicted_OnEviction(t *testing.T) {
	var evictedKey string
	var evictedValue testValue
	lru := NewLRU[string, testValue](5, func(key string, value testValue) {
		evictedKey = key
		evictedValue = value
	})
	lru.Add("a", "12345")
	lru.Add("b", "12345")
	if evictedKey != "a" || evictedValue != "12345" {
		t.Fatalf("expected a/12345, got %v/%v", evictedKey, evictedValue)
	}
}

func TestOnEvicted_OnRemove(t *testing.T) {
	var evictedKey string
	lru := NewLRU[string, testValue](100, func(key string, value testValue) {
		evictedKey = key
	})
	lru.Add("key1", "value1")
	lru.Remove("key1")
	if evictedKey != "key1" {
		t.Fatalf("expected key1, got %s", evictedKey)
	}
}

func TestMaxBytesZero(t *testing.T) {
	lru := NewLRU[string, testValue](0, nil)
	for i := 0; i < 100; i++ {
		lru.Add(fmt.Sprintf("key%d", i), "value")
	}
	if lru.Len() != 100 {
		t.Fatalf("expected 100, got %d", lru.Len())
	}
}

func TestConcurrentAddAndGet(t *testing.T) {
	lru := NewLRU[string, testValue](0, nil)
	var wg sync.WaitGroup
	n := 100
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("key%d", i)
			lru.Add(key, testValue(fmt.Sprintf("val%d", i)))
			v, ok := lru.Get(key)
			if !ok {
				t.Errorf("key %s not found after add", key)
				return
			}
			if v != testValue(fmt.Sprintf("val%d", i)) {
				t.Errorf("key %s: expected val%d, got %s", key, i, v)
			}
		}(i)
	}
	wg.Wait()
	if lru.Len() != n {
		t.Errorf("expected Len %d, got %d", n, lru.Len())
	}
}

func TestConcurrentAddRemove(t *testing.T) {
	lru := NewLRU[string, testValue](0, nil)
	var wg sync.WaitGroup
	n := 50
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("key%d", i)
			lru.Add(key, testValue(fmt.Sprintf("val%d", i)))
		}(i)
	}
	wg.Wait()

	removed := make(map[string]bool)
	var mu sync.Mutex
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("key%d", i)
			ok := lru.Remove(key)
			if ok {
				mu.Lock()
				removed[key] = true
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()

	if len(removed) != n {
		t.Errorf("expected %d removed keys, got %d", n, len(removed))
	}
	if lru.Len() != 0 {
		t.Errorf("expected Len 0 after removing all, got %d", lru.Len())
	}
}

func TestConcurrentMixedOperations(t *testing.T) {
	lru := NewLRU[string, testValue](0, nil)
	var wg sync.WaitGroup
	n := 50

	// Concurrently add, get, remove, and check Len
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("key%d", i)
			lru.Add(key, testValue(fmt.Sprintf("val%d", i)))
			lru.Get(key)
			lru.Len()
			lru.Remove(key)
			lru.Len()
		}(i)
	}
	wg.Wait()

	if lru.Len() != 0 {
		t.Errorf("expected Len 0 after operations, got %d", lru.Len())
	}
}

func TestConcurrentEviction(t *testing.T) {
	var mu sync.Mutex
	evicted := make(map[string]testValue)
	lru := NewLRU[string, testValue](50, func(key string, value testValue) {
		mu.Lock()
		evicted[key] = value
		mu.Unlock()
	})
	var wg sync.WaitGroup
	n := 100
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("key%d", i)
			lru.Add(key, testValue("xxxxx"))
		}(i)
	}
	wg.Wait()

	// nBytes should not exceed maxBytes
	if lru.Len() > 10 {
		t.Errorf("expected at most 10 entries due to eviction, got %d", lru.Len())
	}
}

func TestConcurrentClearAndAdd(t *testing.T) {
	lru := NewLRU[string, testValue](0, nil)
	var wg sync.WaitGroup

	// One goroutine repeatedly clears
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 50; i++ {
			lru.Clear()
		}
	}()

	// Other goroutines add and get concurrently
	for j := 0; j < 20; j++ {
		wg.Add(1)
		go func(base int) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				key := fmt.Sprintf("key%d-%d", base, i)
				lru.Add(key, testValue(fmt.Sprintf("val%d", i)))
				lru.Get(key)
			}
		}(j)
	}
	wg.Wait()
}
