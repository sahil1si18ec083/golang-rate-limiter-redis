package algorithms

import (
	"fmt"
	"go-rate-limiter/internal/storage"
	"strconv"
	"time"
)

type Unknown struct {
	Tokens     int64 `redis:"tokens"`
	LastRefill int64 `redis:"last_refill"`
}

func AllowTokenBucket(ip string) bool {

	key := fmt.Sprintf("rl:token:%s", ip)

	now := time.Now().Unix()

	capacity := int64(10)
	refillRate := int64(1)

	result, _ := storage.Rdb.HGetAll(storage.Ctx, key).Result()

	var tokens int64
	var lastRefill int64

	if len(result) == 0 {
		tokens = capacity
		lastRefill = now
	} else {
		tokens, _ = strconv.ParseInt(result["tokens"], 10, 64)
		lastRefill, _ = strconv.ParseInt(result["last_refill"], 10, 64)
	}

	// refill tokens
	diff := now - lastRefill
	added := diff * refillRate

	tokens = min(capacity, tokens+added)

	if tokens <= 0 {
		return false
	}

	tokens--

	storage.Rdb.HSet(storage.Ctx, key,
		"tokens", tokens,
		"last_refill", now,
	)

	storage.Rdb.Expire(storage.Ctx, key, 120*time.Second)

	return true

}
