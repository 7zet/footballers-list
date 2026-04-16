package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

type Footballer struct {
	Name string `form:"name" json:"name"`
	Team string `form:"team" json:"team"`
}

var players []Footballer

func main() {
	r := gin.Default()

	r.LoadHTMLGlob("templates/*")

	r.GET("/home", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"message": "Welcome to the home page",
		})
	})

	r.GET("/home/players", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"message": "Futbolchilar ro'yxati",
			"players": players,
		})
	})



	auth := r.Group("/admin", gin.BasicAuth(gin.Accounts{
		"admin": "12345",
	}))

	{
		auth.POST("/add", func(c *gin.Context) {
			var footballer Footballer

			if err := c.ShouldBind(&footballer); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "Malumot notogri kiritildi"})
					return 
			}

			players = append(players, footballer)

			c.JSON(http.StatusOK, gin.H{
				"message": "Futbolchi qoshildi!",
				"data": footballer,
			})

			c.Redirect(http.StatusSeeOther, "/home/players")

		})
	}

	r.Run(":9191")
}

