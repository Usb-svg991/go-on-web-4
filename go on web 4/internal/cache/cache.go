package cache

import (
    "encoding/json"
    "sync"
)

type Cache struct {
    mu sync.RWMutex
    data map[string]json.RawMessage
}

func New() *Cache {
    return &Cache{data: make(map[string]json.RawMessage)}
}

func (c *Cache) Set(id string, value json.RawMessage) {
    copyValue := append(json.RawMessage(nil), value...)
    c.mu.Lock()
    c.data[id] = copyValue
    c.mu.Unlock()
}

func (c *Cache) Get(id string) (json.RawMessage, bool) {
    c.mu.RLock()
    value, ok := c.data[id]
    copyValue := append(json.RawMessage(nil), value...)
    c.mu.RUnlock()
    return copyValue, ok
}

func (c *Cache) Len() int {
    c.mu.RLock()
    defer c.mu.RUnlock()
    return len(c.data)
}
