package inits

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

var Rdb *redis.Client

var ctx = context.Background()

func RedisInit() {
	// 获取Redis配置（Nacos优先，本地配置备选）
	redisConfig := GetRedisConfigFromNacosOrLocal()

	Rdb = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", redisConfig["Host"], redisConfig["Port"]),
		Password: redisConfig["Password"].(string),
		DB:       redisConfig["Database"].(int),
	})
	// 不要在这里 Close，因为需要在整个应用生命周期中保持连接

	err := Rdb.Ping(ctx).Err()
	if err != nil {
		panic("redis连接失败")
	}
	fmt.Println("redis连接成功")
}
