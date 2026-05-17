package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

var admin = "admin"
var customer = "customer"

func main() {
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "Sunucu çalışıyor")
	})

	r.GET("/login", login)
	r.Run(":8080")
}

func login(c *gin.Context) {
	input := c.DefaultQuery("login", customer)

	if input == admin {
		c.String(http.StatusOK, "gizli giriş sayfası")
	} else {
		c.String(http.StatusOK, "normal giriş sayfası")
	}
}
