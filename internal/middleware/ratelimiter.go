package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ulule/limiter/v3"
	"github.com/ulule/limiter/v3/drivers/store/memory"

	"earthquake-visualization/internal/logger"
)

func RateLimiter(appLogger logger.Logger) gin.HandlerFunc {
	rate := limiter.Rate{
		Period: time.Minute,
		Limit:  60,
	}

	store := memory.NewStore()

	limiter := limiter.New(store, rate, limiter.WithTrustForwardHeader(true))

	return func(c *gin.Context) {
		ctx := c.Request.Context()
		ip := c.ClientIP()
		requestID := GetRequestIDFromContext(c)

		context, err := limiter.Get(ctx, ip)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			c.Abort()
			return
		}
		if context.Reached {
			// 記錄被限流的請求
			logRateLimitCheck(c, appLogger, ip, requestID, &context, true)

			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests"})
			c.Abort()
			return
		}

		// 記錄正常通過的請求
		logRateLimitCheck(c, appLogger, ip, requestID, &context, false)

		c.Next()

	}
}

func logRateLimitCheck(c *gin.Context, appLogger logger.Logger, ip string, requestID string, context *limiter.Context, exceeded bool) {
	ctxLogger := appLogger.WithContext(c.Request.Context())

	message := "Rate limit check passed"
	if exceeded {
		message = "Rate limit exceeded"
	}

	logFields := []logger.Field{
		logger.String("ip", ip),
		logger.String("method", c.Request.Method),
		logger.String("path", c.Request.URL.Path),
		logger.String("user_agent", c.Request.UserAgent()),
		logger.String("request_id", requestID),
		logger.Int64("limit", context.Limit),
		logger.Int64("remaining", context.Remaining),
		logger.Any("reset_time", context.Reset),
	}

	if exceeded {
		ctxLogger.Warn(message, logFields...)
	} else {
		ctxLogger.Info(message, logFields...)
	}
}
