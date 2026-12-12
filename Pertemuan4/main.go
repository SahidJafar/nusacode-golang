package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tugas4/app/route"
	"tugas4/common/config"
	"tugas4/common/handler/log"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

var connections = []string{"postgres", "redis"}

func init() {
	// load environment lalu buka koneksi database / redis
	config.Environment()
	config.SetupOpen(connections)
}

func main() {
	ginEngine := gin.Default()

	// api health check
	ginEngine.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// mapping route per domain
	route.DomainProfile(ginEngine)

	server := &http.Server{
		Addr:    viper.GetString("server.port"),
		Handler: ginEngine,
	}

	go func() {
		log.Logrus("info", fmt.Sprintf("server running on %s", server.Addr))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Logrus("error", fmt.Sprintf("server stopped: %v", err))
		}
	}()

	// tunggu sinyal OS shutdown (Ctrl+C / SIGTERM)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	server.Shutdown(ctx)

	// tutup semua koneksi
	config.SetupClose(connections)
	log.Logrus("info", "server shutdown gracefully")
}
