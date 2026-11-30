package basedesign

import (
	"sync"
	"time"
)

type Cache struct {
	rwm      *sync.RWMutex
	capacity int
	store    map[string]string
	lru      EvictionStrategy
}

func NewCache(capacity int) *Cache {
	return &Cache{
		rwm:      &sync.RWMutex{},
		capacity: capacity,
		store:    map[string]string{},
		lru:      NewLRUEvictionStrategy(capacity),
	}
}

func (c *Cache) Get(key string) (string, bool) {
	c.rwm.Lock()
	defer c.rwm.Unlock()
	value, ok := c.store[key]
	if !ok {
		return "", ok
	}

	// keep eviction data structures in sync
	c.lru.RecordOperation(key)

	return value, true
}

func (c *Cache) Set(key string, value string) {
	c.rwm.Lock()
	defer c.rwm.Unlock()

	_, ok := c.store[key]
	c.store[key] = value

	// keep eviction data structures in sync
	c.lru.RecordOperation(key)

	// check if eviction is needed
	if !ok {
		evictedKeys := c.lru.Evict()
		for _, k := range evictedKeys {
			delete(c.store, k)
		}
	}
}

type EvictionStrategy interface {
	RecordOperation(key string)
	Evict() []string
}

type LRUEvictionStrategy struct {
	totalCapacity int
	keys          map[string]*LRUNode
	head          *LRUNode
	tail          *LRUNode
	curCapacity   int
}

func NewLRUEvictionStrategy(totalCapacity int) *LRUEvictionStrategy {
	h := NewLRUNode("")
	t := NewLRUNode("")

	h.next = nil
	h.prev = t

	t.next = h
	t.prev = nil
	return &LRUEvictionStrategy{
		totalCapacity: totalCapacity,
		keys:          map[string]*LRUNode{},
		head:          h,
		tail:          t,
	}
}

func (lru *LRUEvictionStrategy) RecordOperation(key string) {
	v, ok := lru.keys[key]
	var curNode *LRUNode
	if !ok {
		curNode = NewLRUNode(key)
		lru.keys[key] = curNode
		lru.curCapacity++
	} else {
		curNode = v

		prevNode := curNode.prev
		nextNode := curNode.next

		prevNode.next = nextNode
		nextNode.prev = prevNode

		curNode.next = nil
		curNode.prev = nil
	}

	// move/put the node at the front position
	curNode.next = lru.head
	curNode.prev = lru.head.prev
	lru.head.prev.next = curNode
	lru.head.prev = curNode
}

func (lru *LRUEvictionStrategy) Evict() []string {
	evictedKeys := []string{}
	for true {
		if lru.curCapacity > lru.totalCapacity {
			lastNode := lru.tail.next
			newLastNode := lastNode.next

			lru.tail.next = newLastNode
			newLastNode.prev = lru.tail

			// GC
			lastNode.next = nil
			lastNode.prev = nil

			delete(lru.keys, lastNode.key)
			evictedKeys = append(evictedKeys, lastNode.key)
			lru.curCapacity--
		} else {
			break
		}
	}

	return evictedKeys
}

type LRUNode struct {
	key       string
	timestamp time.Time
	next      *LRUNode
	prev      *LRUNode
}

func NewLRUNode(k string) *LRUNode {
	return &LRUNode{
		key:       k,
		timestamp: time.Now(), // in real system this should be storage driven to prevent clock skew bugs
	}
}
