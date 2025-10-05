package earthquake

import "github.com/gin-gonic/gin"

// RegisterRoutes 註冊地震模組的所有路由
// 路由設計遵循 RESTful API 原則和最佳實踐
func RegisterRoutes(router gin.IRouter, handler *EarthquakeHandler) {
	earthquakes := router.Group("/earthquakes")
	{
		// === CRUD 操作 (RESTful 設計) ===
		earthquakes.POST("", handler.CreateEarthquake)       // POST /earthquakes
		earthquakes.GET("/:id", handler.GetEarthquake)       // GET /earthquakes/{id}
		earthquakes.PUT("/:id", handler.UpdateEarthquake)    // PUT /earthquakes/{id}
		earthquakes.DELETE("/:id", handler.DeleteEarthquake) // DELETE /earthquakes/{id}

		// === 業務查詢操作 (具體路由要在參數路由之前) ===
		earthquakes.GET("/dangerous", handler.GetDangerousEarthquakes) // GET /earthquakes/dangerous
		earthquakes.GET("/nearby", handler.GetNearbyEarthquakes)       // GET /earthquakes/nearby
		earthquakes.GET("/search", handler.SearchEarthquakes)          // GET /earthquakes/search

		// === 統計分析操作 ===
		earthquakes.GET("/trends", handler.AnalyzeSeismicTrends)        // GET /earthquakes/trends
		earthquakes.GET("/statistics", handler.GetEarthquakeStatistics) // GET /earthquakes/statistics
	}
}
