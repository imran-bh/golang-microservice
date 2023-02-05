package main

import "github.com/gin-gonic/gin"

func main() {
    router := gin.Default()
    
    router.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "status": "ok",
        })
    })
    
    router.GET("/users/:id", func(c *gin.Context) {
        id := c.Param("id")
        c.JSON(200, gin.H{
            "id": id,
            "name": "John Doe",
        })
    })
    
    router.Run(":8080")
}