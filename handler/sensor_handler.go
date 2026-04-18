package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"iot-dht-server/model"
)

// SensorHandler: ESP8266 POST ➜ /api/sensor
func SensorHandler(c *gin.Context) {
	tempStr := c.PostForm("temperature")
	humStr  := c.PostForm("humidity")

	t, err1 := strconv.ParseFloat(tempStr, 64)
	h, err2 := strconv.ParseFloat(humStr, 64)
	if err1 != nil || err2 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}

	data, err := model.InsertSensorData(t, h)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// ⚡ push ke semua client Flutter
	broadcast(data)

	c.JSON(http.StatusOK, gin.H{"status": "saved"})
}
func SensorLatest(c *gin.Context) {
	data, err := model.GetLatestSensor()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// gin otomatis JSON:
	c.JSON(http.StatusOK, data)
}
