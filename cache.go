package main

import (
	"log"
	"os"
	"sync"
	"time"
)

type cacheEntry struct {
	data     []byte
	expireAt time.Time
}

var (
	urlCache sync.Map
	cacheTTL time.Duration
	cacheMain bool
	cacheSub  bool
)

func initCache() {
	cacheMain = os.Getenv("CACHE_MAIN") != "false"
	cacheSub = os.Getenv("CACHE_SUB") != "false"

	ttlStr := os.Getenv("CACHE_TTL")
	if ttlStr == "" {
		ttlStr = "10m"
	}
	var err error
	cacheTTL, err = time.ParseDuration(ttlStr)
	if err != nil {
		cacheTTL = 10 * time.Minute
	}

	log.Printf("cache config: main=%v, sub=%v, ttl=%v", cacheMain, cacheSub, cacheTTL)
}

func cacheGet(key string) ([]byte, bool) {
	val, ok := urlCache.Load(key)
	if !ok {
		return nil, false
	}
	entry := val.(*cacheEntry)
	if time.Now().After(entry.expireAt) {
		urlCache.Delete(key)
		return nil, false
	}
	return entry.data, true
}

func cacheSet(key string, data []byte) {
	urlCache.Store(key, &cacheEntry{
		data:     data,
		expireAt: time.Now().Add(cacheTTL),
	})
}

func fetchWithCache(url string, useCache bool, ua string) ([]byte, error) {
	if useCache {
		if data, ok := cacheGet(url); ok {
			return data, nil
		}
	}

	data, err := fetchURL(url, ua)
	if err != nil {
		return nil, err
	}

	if useCache {
		cacheSet(url, data)
	}

	return data, nil
}
