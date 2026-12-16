package main

import (
	"apiProjectGo/funcoes"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.GET("/albums", funcoes.GetAlbums)
	router.POST("/albums", funcoes.PostAlbums)
	router.GET("/albums/:id", funcoes.GetAlbumsID)
	router.Run("localhost:8080")
}



