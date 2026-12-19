package named2qm

import (
	"sync"
)

const (
	_DefaultCacheCapacity = 4096
	maxCachedSQLBytes     = 16 << 10
	maxGenerationBytes    = 4 << 20
)

// 双代缓存同时限制条目数和每代 SQL 文本的总字节数。
// 文本预算包含原始和改写后的 SQL，不包含 Go 容器及参数元数据。
type twoGenCache struct {
	mu       sync.RWMutex
	hot      map[string]ParsedResult // 当前活跃代。
	cold     map[string]ParsedResult // 上一代（待淘汰）。
	capacity int
	hotBytes int
}

func newTwoGenCache(capacity int) *twoGenCache {
	return &twoGenCache{
		hot:      make(map[string]ParsedResult, capacity),
		cold:     make(map[string]ParsedResult),
		capacity: capacity,
	}
}

// load 从缓存中读取。hot 未命中时查 cold，cold 命中则将条目提升至 hot。
func (c *twoGenCache) load(key string) (ParsedResult, bool) {
	c.mu.RLock()
	if v, ok := c.hot[key]; ok {
		c.mu.RUnlock()
		return v, true
	}
	v, ok := c.cold[key]
	c.mu.RUnlock()

	if ok {
		// 将 cold 中命中的条目提升到 hot，使其不因下次轮转而丢失。
		c.store(key, v)
	}
	return v, ok
}

// store 将条目写入 hot 代。hot 满时触发轮转：cold = hot，hot = 新空 map。
func (c *twoGenCache) store(key string, value ParsedResult) {
	if len(key) > maxCachedSQLBytes {
		return
	}
	size := len(key) + len(value.Sql)
	c.mu.Lock()
	defer c.mu.Unlock()

	// 并发解析和冷缓存提升可能重复提交相同 SQL。
	if _, ok := c.hot[key]; ok {
		return
	}
	if len(c.hot) >= c.capacity || c.hotBytes+size > maxGenerationBytes {
		c.cold = c.hot
		c.hot = make(map[string]ParsedResult, c.capacity)
		c.hotBytes = 0
	}
	c.hot[key] = value
	c.hotBytes += size
}

// parsedSqlCache 是 ParseNamedSql 使用的包级共享缓存实例。
var parsedSqlCache = newTwoGenCache(_DefaultCacheCapacity)
