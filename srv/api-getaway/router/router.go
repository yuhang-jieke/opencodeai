package router

import (
	"github.com/gin-gonic/gin"
	"github.com/yuhang-jieke/opencodeai/srv/api-getaway/handler/server"
	"github.com/yuhang-jieke/opencodeai/srv/api-getaway/middleware"
)

func Router() *gin.Engine {
	r := gin.Default()

	// 全局限流中间件
	r.Use(middleware.GlobalRateLimitMiddleware())

	// 指标收集中间件
	r.Use(middleware.MetricsMiddleware())

	// 接口级别限流
	goods := r.Group("/goods")
	{
		goods.POST("/add", middleware.RateLimitMiddleware(), server.GoodsAdd)
		goods.POST("/update", middleware.RateLimitMiddleware(), server.GoodsUpdate)
		goods.POST("/del", middleware.RateLimitMiddleware(), server.GoodsDel)
		goods.GET("/id", middleware.RateLimitMiddleware(), server.GoodsId)
		goods.GET("/search", middleware.RateLimitMiddleware(), server.GoodsSearch)
	}

	return r
}
