package api

import (
	"github.com/gin-gonic/gin"
	"iterapp/internal/api/handlers"
	"iterapp/internal/middleware"
	"iterapp/internal/services/solver"
)

func BuildRouter(svc solver.Service) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	// базовые мидлвари
	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.Logging())

	// health
	r.GET("/health", handlers.Health())

	v1 := r.Group("/api/v1")
	{
		root := handlers.NewRootHandlers(svc)

		rootgrp := v1.Group("/root")
		{
			rootgrp.POST("/bracket", root.Bracket)       // п.1 поиск интервалов
			rootgrp.POST("/fixed/check", root.FixedCheck) // п.2 проверка сходимости g
			rootgrp.POST("/solve", root.Solve)            // п.3–5 решение + трасса
			rootgrp.POST("/sweepTol", root.SweepTol)      // п.6 скорость vs точность
			rootgrp.POST("/compare", root.Compare)        // п.7 скорость vs алгоритм
		}
	}
	return r
}
