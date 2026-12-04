package router

import (
	"flash-sale/internal/handler"
	"flash-sale/internal/middleware"
	"flash-sale/internal/repository"
	"flash-sale/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func SetUp(db *gorm.DB, rdb *redis.Client) (*gin.Engine, *service.SeckillService) {
	r := gin.New()
	r.Use(middleware.Recovery())
	r.Use(middleware.Logger())
	repoProduct := repository.NewRepoProduct(db)
	repoOrder := repository.NewRepoOrder(db)
	ps := service.NewProductService(repoProduct)
	os := service.NewSeckillService(db, rdb, repoProduct, repoOrder)
	api := r.Group("/api")
	{
		api.GET("/product/:id", handler.ListProduct(ps))
		api.POST("/seckill", middleware.RateLimit(500, 1000), handler.SecKill(os))
	}
	return r, os
}
