package repositories

import (
	"context"
	"encoding/json"
	"time"

	"flight-search-aggregation/internal/core/domain"
	"flight-search-aggregation/internal/core/ports"

	"github.com/redis/go-redis/v9"
)

type RedisCacheRepository struct {
	client *redis.Client
}

func NewRedisCacheRepository(addr string) ports.CacheRepository {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	return &RedisCacheRepository{
		client: client,
	}
}

func (r *RedisCacheRepository) Get(ctx context.Context, key string) (domain.SearchResponse, error) {
	val, err := r.client.Get(ctx, key).Result()
	if err != nil {
		return domain.SearchResponse{}, err
	}

	var result domain.SearchResponse
	if err := json.Unmarshal([]byte(val), &result); err != nil {
		return domain.SearchResponse{}, err
	}

	return result, nil
}

func (r *RedisCacheRepository) Set(ctx context.Context, key string, value domain.SearchResponse, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return r.client.Set(ctx, key, data, ttl).Err()
}
