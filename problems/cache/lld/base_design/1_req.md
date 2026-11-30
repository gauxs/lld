# Extensible In-Memory Cache

Design an in-memory key-value cache library that applications can embed.

## About Product
- Holds volatile data in fast-access storage (in-memory).
- Stores simple key-value pairs where keys are strings and values are strings.
- Bounded cache: when full and a new key is inserted, the eviction policy selects a victim to evict.
- Capacity is defined by the maximum number of keys, not byte size.
- Updating an existing key overwrites its value in place and does not increase key count or trigger eviction (unlike a byte-sized cache, where a larger value could force eviction).
- Core operations are `Get(key)` and `Set(key, value)`.
- `Get(key)` returns `"", false` on a cache miss.
- Accessed concurrently by multiple threads/goroutines.

## Out of Scope
- TTL / time-based expiration
- Backing-store persistence (write-through / write-back)
- Multi-level caching
- Distributed caching / cross-node sharding

## Functional Requirements
- Bounded in-memory key-value store with pluggable eviction policies.
- `Get(key) -> (string,bool)`
- `Set(key, value)`
- Capacity is a positive (`> 0`) integer representing max key count.

## Non-Functional Requirements
- Thread-safe under concurrent reads and writes without data races or broken eviction state.
- Fast `O(1)` average-case `Get` and `Set` (for standard policies like LRU).