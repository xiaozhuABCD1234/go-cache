package cache

import (
	"container/list"
	"sync"
)

type LRUCache[K comparable, V Value] struct {
	maxBytes  int64                // 最大允许存储的字节数
	nBytes    int64                // 当前已使用的字节数
	ll        *list.List           // 双向链表
	cache     map[K]*list.Element  // 哈希表，键 -> 链表节点
	OnEvicted func(key K, value V) // 淘汰时的回调函数（可选）
	mu        sync.Mutex
}

// 链表节点存储的数据
type entry[K comparable, V Value] struct {
	key   K
	value V
}

func NewLRU[K comparable, V Value](maxBytes int64, OnEvicted func(K, V)) *LRUCache[K, V] {
	return &LRUCache[K, V]{
		maxBytes:  maxBytes,
		nBytes:    0,
		ll:        list.New(),
		cache:     make(map[K]*list.Element),
		OnEvicted: OnEvicted,
	}
}

func (c *LRUCache[K, V]) Add(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ele, ok := c.cache[key]; ok {
		c.ll.MoveToFront(ele)
		v := ele.Value.(*entry[K, V])
		c.nBytes += int64(value.Len() - v.value.Len())
		v.value = value
	} else {
		ele := c.ll.PushFront(&entry[K, V]{key: key, value: value})
		c.cache[key] = ele
		c.nBytes += int64(value.Len())
	}
	if c.maxBytes > 0 {
		for c.nBytes > c.maxBytes {
			c.removeOldest()
		}
	}
}

func (c *LRUCache[K, V]) removeOldest() {
	ele := c.ll.Back()
	if ele == nil {
		return
	}
	c.ll.Remove(ele)
	v := ele.Value.(*entry[K, V])
	delete(c.cache, v.key)
	c.nBytes -= int64(v.value.Len())
	if c.OnEvicted != nil {
		c.OnEvicted(v.key, v.value)
	}
}

func (c *LRUCache[K, V]) Get(key K) (value V, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ele, ok := c.cache[key]; ok {
		c.ll.MoveToFront(ele)
		v := ele.Value.(*entry[K, V])
		return v.value, true
	}
	var zero V
	return zero, false
}

func (c *LRUCache[K, V]) Remove(key K) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ele, ok := c.cache[key]; ok {
		c.ll.Remove(ele)
		v := ele.Value.(*entry[K, V])
		delete(c.cache, v.key)
		c.nBytes -= int64(v.value.Len())
		if c.OnEvicted != nil {
			c.OnEvicted(v.key, v.value)
		}
		return true
	}
	return false
}

func (c *LRUCache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ll.Len()
}

func (c *LRUCache[K, V]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ll = list.New()
	c.cache = make(map[K]*list.Element)
	c.nBytes = 0
}
