package algorithms

import (
	"fmt"
	"time"

	"go-rate-limiter/internal/storage"

	"github.com/redis/go-redis/v9"
)

func AllowSlidingWindow(ip string) bool {

	key := fmt.Sprintf("rl:ip:%s", ip)

	now := time.Now().Unix()

	window := int64(60)
	limit := int64(5)

	// 1️⃣ Remove requests older than the window
	minScore := "0"
	maxScore := fmt.Sprintf("%d", now-window)

	storage.Rdb.ZRemRangeByScore(storage.Ctx, key, minScore, maxScore)

	// 2️⃣ Count requests inside the window
	count, err := storage.Rdb.ZCard(storage.Ctx, key).Result()
	if err != nil {
		return true
	}

	// 3️⃣ Check limit
	if count >= limit {
		return false
	}

	// 4️⃣ ADD CURRENT REQUEST HERE
	_, err = storage.Rdb.ZAdd(storage.Ctx, key, redis.Z{
		Score:  float64(now),
		Member: now,
	}).Result()

	if err != nil {
		return true
	}

	// 5️⃣ Expire key automatically
	storage.Rdb.Expire(storage.Ctx, key, time.Duration(window)*time.Second)

	return true
}
