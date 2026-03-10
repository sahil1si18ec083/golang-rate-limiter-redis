package algorithms

import (
	"fmt"
	"go-rate-limiter/internal/storage"
	"time"
)

func AllowRequest(ip string) bool {
	key := fmt.Sprintf("rl:ip:%s", ip)

	count, err := storage.Rdb.Incr(storage.Ctx, key).Result()
	if err != nil {
		return true
	}
	if count == 1 {
		storage.Rdb.Expire(storage.Ctx, key, 60*time.Second)
	}
	limit := int64(5)
	if count > limit {
		return false
	}

	return true
}
