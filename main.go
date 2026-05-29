package main

import (
	"Note/controllers"
	"Note/db"
	"Note/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	conn := db.DB()
	Route := gin.Default()

	//

	// Register
	Route.POST("/Register", controllers.Register(conn))
	// Login
	Route.POST("/Login", controllers.Login(conn))

	Protected := Route.Group("/")
	Protected.Use(middleware.AuthMiddleware())
	{

		Protected.GET("/Note", controllers.GetNote(conn))
		Protected.GET("/Note/:id", controllers.GetNoteById(conn))
		Protected.POST("/Note", controllers.PostNote(conn))
		Protected.PUT("/Note/:id", controllers.PutNote(conn))
		Protected.DELETE("/Note/:id", controllers.DeleteNote(conn))

		Admin := Protected.Group("/Admin")
		Admin.Use(middleware.AdminMiddleware())
		{
			// User
			Admin.GET("/Users", controllers.GetUsers(conn))
			Admin.GET("/User/:id", controllers.GetUserById(conn))
			Admin.PUT("/User/:id", controllers.Putuser(conn))
			Admin.DELETE("/User/:id", controllers.DeleteUser(conn))
			Admin.GET("/User/me", controllers.GetCurrentUser(*conn))
		}
	}

	Route.Run()
}
