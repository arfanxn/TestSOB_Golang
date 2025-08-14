package routers

import (
	"github.com/gin-gonic/gin"

	"sob-test/controllers"
	"sob-test/middlewares"
)

func NewRouter(tc *controllers.TenantController, jwtMid *middlewares.JWTMiddleware) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middlewares.RequestLogger())

	api := r.Group("/api")

	// If you want to add JWT protection:
	// api.Use(jwtMid.Handler())

	api.POST("/tenants", tc.CreateTenant)
	api.DELETE("/tenants/:id", tc.DeleteTenant)
	api.PUT("/tenants/:id/config/concurrency", tc.UpdateConcurrency)
	api.GET("/messages", tc.ListMessages)

	r.GET("/healthz", func(c *gin.Context) { c.String(200, "ok") })

	// expose Prometheus metrics if you want (add promhttp.Handler() route)
	return r
}
