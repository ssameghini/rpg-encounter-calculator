package main

import (
	"github.com/gin-gonic/gin"
	"github.com/rpg-encounter-calculator/cmd/controllers"
)

func main() {
	router := gin.Default()

	router.GET("/treasures", controllers.ListTreasures)

	router.Run(":30000")
}
