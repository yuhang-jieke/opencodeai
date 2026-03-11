package middleware

import (
	"fmt"
	"log"
	"net/http"
	"time"

	sentinel "github.com/alibaba/sentinel-golang/api"
	"github.com/alibaba/sentinel-golang/core/base"
	"github.com/gin-gonic/gin"
)

// RateLimitMiddleware 限流中间件
// 使用 Sentinel 实现流量控制
func RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查是否启用限流
		if !IsEnabled() {
			c.Next()
			return
		}

		// 获取资源名称（接口路径）
		resource := c.FullPath()
		if resource == "" {
			resource = c.Request.URL.Path
		}

		// 创建 Sentinel 入口
		entry, blockError := sentinel.Entry(
			resource,
			sentinel.WithResourceType(base.ResTypeAPIGateway),
			sentinel.WithTrafficType(base.Inbound),
		)

		if blockError != nil {
			// 被限流
			handleBlockedRequest(c, resource, blockError)
			return
		}

		// 记录开始时间
		startTime := time.Now()

		// 执行后续处理
		c.Next()

		// 记录响应时间和状态码
		latency := time.Since(startTime)
		statusCode := c.Writer.Status()

		// 添加监控指标到响应头（可选）
		c.Header("X-RateLimit-Resource", resource)
		c.Header("X-Response-Time", latency.String())

		// 退出 Sentinel 入口
		entry.Exit()

		// 记录慢请求
		if latency > 500*time.Millisecond {
			log.Printf("[RateLimit] 慢请求: %s %s, 耗时: %v, 状态码: %d",
				c.Request.Method, resource, latency, statusCode)
		}
	}
}

// RateLimitMiddlewareWithResource 带自定义资源名的限流中间件
func RateLimitMiddlewareWithResource(resourceName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !IsEnabled() {
			c.Next()
			return
		}

		entry, blockError := sentinel.Entry(
			resourceName,
			sentinel.WithResourceType(base.ResTypeAPIGateway),
			sentinel.WithTrafficType(base.Inbound),
		)

		if blockError != nil {
			handleBlockedRequest(c, resourceName, blockError)
			return
		}

		startTime := time.Now()
		c.Next()
		latency := time.Since(startTime)

		c.Header("X-RateLimit-Resource", resourceName)
		c.Header("X-Response-Time", latency.String())

		entry.Exit()
	}
}

// GlobalRateLimitMiddleware 全局限流中间件
func GlobalRateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !IsEnabled() {
			c.Next()
			return
		}

		entry, blockError := sentinel.Entry(
			"global",
			sentinel.WithResourceType(base.ResTypeAPIGateway),
			sentinel.WithTrafficType(base.Inbound),
		)

		if blockError != nil {
			handleBlockedRequest(c, "global", blockError)
			return
		}

		c.Next()
		entry.Exit()
	}
}

// IPRateLimitMiddleware 基于IP的限流中间件
func IPRateLimitMiddleware(threshold int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !IsEnabled() {
			c.Next()
			return
		}

		// 获取客户端IP
		clientIP := c.ClientIP()
		resource := fmt.Sprintf("ip:%s", clientIP)

		entry, blockError := sentinel.Entry(
			resource,
			sentinel.WithResourceType(base.ResTypeAPIGateway),
			sentinel.WithTrafficType(base.Inbound),
		)

		if blockError != nil {
			handleBlockedRequest(c, resource, blockError)
			return
		}

		c.Next()
		entry.Exit()
	}
}

// UserRateLimitMiddleware 基于用户的限流中间件
func UserRateLimitMiddleware(userIDKey string, threshold int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !IsEnabled() {
			c.Next()
			return
		}

		// 获取用户ID
		userID := c.GetString(userIDKey)
		if userID == "" {
			userID = c.GetHeader("X-User-ID")
		}

		if userID == "" {
			// 没有用户ID，跳过用户级限流
			c.Next()
			return
		}

		resource := fmt.Sprintf("user:%s", userID)

		entry, blockError := sentinel.Entry(
			resource,
			sentinel.WithResourceType(base.ResTypeAPIGateway),
			sentinel.WithTrafficType(base.Inbound),
		)

		if blockError != nil {
			handleBlockedRequest(c, resource, blockError)
			return
		}

		c.Next()
		entry.Exit()
	}
}

// HotspotParamRateLimitMiddleware 热点参数限流中间件
func HotspotParamRateLimitMiddleware(resourceName string, paramExtractor func(*gin.Context) interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !IsEnabled() {
			c.Next()
			return
		}

		// 提取热点参数
		param := paramExtractor(c)
		if param == nil {
			c.Next()
			return
		}

		// 热点参数限流需要使用 AttachArgs
		entry, blockError := sentinel.Entry(
			resourceName,
			sentinel.WithResourceType(base.ResTypeAPIGateway),
			sentinel.WithTrafficType(base.Inbound),
			sentinel.WithArgs(param),
		)

		if blockError != nil {
			handleBlockedRequest(c, resourceName, blockError)
			return
		}

		c.Next()
		entry.Exit()
	}
}

// handleBlockedRequest 处理被限流的请求
func handleBlockedRequest(c *gin.Context, resource string, blockError *base.BlockError) {
	// 记录限流日志
	log.Printf("[RateLimit] 请求被限流: %s %s, 原因: %s, 客户端IP: %s",
		c.Request.Method, resource, blockError.BlockMsg(), c.ClientIP())

	// 设置响应头
	c.Header("X-RateLimit-Limited", "true")
	c.Header("X-RateLimit-Resource", resource)
	c.Header("X-RateLimit-Reason", blockError.BlockMsg())

	// 返回限流响应
	c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
		"code":    429,
		"message": "请求过于频繁，请稍后再试",
		"detail": gin.H{
			"resource": resource,
			"reason":   blockError.BlockMsg(),
			"retry_after": func() int {
				// 根据限流类型返回不同的重试时间
				switch blockError.BlockMsg() {
				case "FlowControl":
					return 1 // 流控，1秒后重试
				case "SystemAdaptive":
					return 5 // 系统自适应，5秒后重试
				default:
					return 3 // 默认3秒
				}
			}(),
		},
	})
}

// CircuitBreakerMiddleware 熔断中间件
func CircuitBreakerMiddleware(resourceName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !IsEnabled() {
			c.Next()
			return
		}

		entry, blockError := sentinel.Entry(
			resourceName,
			sentinel.WithResourceType(base.ResTypeAPIGateway),
			sentinel.WithTrafficType(base.Inbound),
		)

		if blockError != nil {
			// 熔断状态
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"code":    503,
				"message": "服务暂时不可用，请稍后再试",
				"detail": gin.H{
					"resource": resourceName,
					"reason":   blockError.BlockMsg(),
				},
			})
			return
		}

		// 使用 defer 处理异常
		defer func() {
			if err := recover(); err != nil {
				// 记录异常
				entry.Exit(base.WithError(fmt.Errorf("%v", err)))
				log.Printf("[CircuitBreaker] 异常: %v, 资源: %s", err, resourceName)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"code":    500,
					"message": "服务内部错误",
				})
			} else {
				entry.Exit()
			}
		}()

		c.Next()
	}
}

// MetricsMiddleware 指标收集中间件（配合限流使用）
func MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		c.Next()

		latency := time.Since(startTime)
		status := c.Writer.Status()

		// 记录请求指标
		resource := c.FullPath()
		if resource == "" {
			resource = c.Request.URL.Path
		}

		// 记录访问日志
		log.Printf("[Metrics] %s %s %d %v %s",
			c.Request.Method,
			resource,
			status,
			latency,
			c.ClientIP(),
		)
	}
}
