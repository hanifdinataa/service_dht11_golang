package main

import (
	"log"

	"iot-dht-server/config"
	"iot-dht-server/handler"
    "github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 1. env
	_ = godotenv.Load() // abaikan error kalau .env tak ada

	// 2. DB
	config.ConnectDB()

	// 3. Router
	r := gin.Default()

	    // → aktifkan CORS
    r.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"*"},          // atau list origin spesifik
        AllowMethods:     []string{"GET", "POST"},
        AllowHeaders:     []string{"Origin", "Content-Type"},
    }))

	r.POST("/api/sensor", handler.SensorHandler) // ESP POST
	r.GET("/ws", handler.WSHandler)              // Flutter WS
    r.GET("/api/sensor/latest", handler.SensorLatest)   // ← data terbaru
// r.GET("/ws", handler.WSHandler)

	log.Println("🚀  Server running on :8080")
	log.Fatal(r.Run(":8080"))
}
