package server

import (
    "github.com/gin-gonic/gin"
    "kinotower/internal/core/logger"
)

func SetupRouter() *gin.Engine {
    r := gin.New()
    r.Use(logger.GinLogger())

    // Здесь подключаем все твои маршруты
    // Пример:
    // r.GET("/api/v1/countries", getCountries)

    return r
}
