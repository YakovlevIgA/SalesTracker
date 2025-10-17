package api

import (
	"sixthOne/cmd/middleware"
	"sixthOne/internal/service"

	"github.com/wb-go/wbf/ginext"
)

type Routers struct {
	Service service.Service
}

func NewRouters(r *Routers) *ginext.Engine {
	app := ginext.New("release")

	app.Use(middleware.LoggingMiddleware())

	apiGroup := app.Group("/v1")
	apiGroup.POST("/items", r.Service.CreateTransaction)
	apiGroup.GET("/items", r.Service.GetTransactions)
	apiGroup.PUT("/items/:id", r.Service.UpdateTransaction)
	apiGroup.DELETE("/items/:id", r.Service.DeleteTransaction)
	apiGroup.GET("/analytics", r.Service.GetAnalytics)

	app.GET("/", func(c *ginext.Context) {
		c.File("./frontend/index.html")
	})

	app.Static("/frontend", "./frontend")

	return app
}
