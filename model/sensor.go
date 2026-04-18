package model

import (
	"time"
	"iot-dht-server/config"
)

type SensorData struct {
	Temperature float64   `json:"temperature"`
	Humidity    float64   `json:"humidity"`
	CreatedAt   time.Time `json:"created_at"`
}

func InsertSensorData(t, h float64) (SensorData, error) {
	res, err := config.DB.Exec(
		"INSERT INTO sensor_data (temperature, humidity) VALUES (?, ?)", t, h)
	if err != nil {
		return SensorData{}, err
	}
	id, _ := res.LastInsertId()
	var d SensorData
	err = config.DB.QueryRow(
		"SELECT temperature, humidity, created_at FROM sensor_data WHERE id = ?", id).
		Scan(&d.Temperature, &d.Humidity, &d.CreatedAt)
	return d, err
}

func GetLatestSensor() (SensorData, error) {
	var d SensorData
	err := config.DB.QueryRow(
		"SELECT temperature, humidity, created_at FROM sensor_data ORDER BY id DESC LIMIT 1").
		Scan(&d.Temperature, &d.Humidity, &d.CreatedAt)
	return d, err
}
