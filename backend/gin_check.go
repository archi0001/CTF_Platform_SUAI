package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"github.com/gin-gonic/gin"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	router.Use(func(c *gin.Context) {
		fmt.Println("Middleware executed")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	publicGroup := router.Group("/api")
	{
		publicGroup.POST("/user/login", func(c *gin.Context) { c.String(200, "login") })
	}

	req2, _ := http.NewRequest("OPTIONS", "/api/user/login", nil)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)
	fmt.Printf("OPTIONS /api/user/login -> %d\n", w2.Code)
}
