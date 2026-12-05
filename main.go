package main

import (
	"context"
	"errors"
	"flash-sale/internal/dependence"
	"flash-sale/internal/router"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	db := dependence.NewMysql()
	rdb := dependence.NewRedis()
	r, seckillSvc := router.SetUp(db, rdb)

	// products stocks write to redis
	err := seckillSvc.InitStockToRedis(context.Background())
	if err != nil {
		panic(err)
	}

	s := http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	go func() {
		if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}
	// close SeckillService
	seckillSvc.Close()
	log.Println("Server exiting")
}
