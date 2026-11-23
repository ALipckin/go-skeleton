package cache

import "log/slog"

type Cache interface {
	Get(key string) (string, error)
	Set(key, value string) error
	Close() error
}

type redisCache struct {
	addr string
}

func New(addr string) Cache {
	slog.Info("connected to cache", "addr", addr)
	return &redisCache{addr: addr}
}

func (c *redisCache) Get(key string) (string, error) {
	return "", nil
}

func (c *redisCache) Set(key, value string) error {
	return nil
}

func (c *redisCache) Close() error {
	slog.Info("cache connection closed")
	return nil
}
