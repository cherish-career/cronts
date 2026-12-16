package tb

import (
	"context"
	"os"
	"testing"

	"github.com/redis/go-redis/v9"
)

func TestTBLimiter_Allow(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("set TEST_REDIS_ADDR to run the Redis integration test")
	}
	redisClient := redis.NewClient(&redis.Options{Addr: addr})
	defer redisClient.Close()
	tbLimiter, err := NewTBLimiter(context.Background(), redisClient)
	if err != nil {
		t.Fatal(err)
	}
	tbLimit := &TBLimit{Rate: 100, Burst: 100, Expire: 10}
	result, err := tbLimiter.Allow(context.Background(), "/test", tbLimit)
	if err != nil {
		t.Fatal(err)
	}
	if result.Allowed != 1 {
		t.Fatalf("unexpected limiter result: %+v", result)
	}
}
