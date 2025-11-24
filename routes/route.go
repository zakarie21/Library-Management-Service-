package routes

import (
	"digital-library/controllers"
	"digital-library/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine,
	adminController *controllers.AdminController,
	userController *controllers.UserController) {

	// Public authentication routes
	r.POST("/signup", userController.Register)
	r.POST("/login", userController.Login)

	// Admin routes
	r.GET("/user", middleware.AuthMiddleware(), middleware.RoleMiddleware("admin"), userController.GetUserByUsername)
	r.POST("/addbook", middleware.AuthMiddleware(), middleware.RoleMiddleware("admin"), adminController.AddBook)
	r.DELETE("/deletebook/:id", middleware.AuthMiddleware(), middleware.RoleMiddleware("admin"), adminController.DeleteBook)
	r.POST("/addauthor", middleware.AuthMiddleware(), middleware.RoleMiddleware("admin"), adminController.AddAuthor)
	r.DELETE("/deleteuser/:id", middleware.AuthMiddleware(), middleware.RoleMiddleware("admin"), adminController.DeleteUser)
	r.PUT("/updatebook", middleware.AuthMiddleware(), middleware.RoleMiddleware("admin"), adminController.UpdateBook)
	r.GET("/listusers", middleware.AuthMiddleware(), middleware.RoleMiddleware("admin"), adminController.ListUsers)

	// user routes
	r.POST("/logout", middleware.AuthMiddleware(), userController.Logout)
	r.POST("/users/borrow/:bookID", middleware.AuthMiddleware(), userController.BorrowBook)
	r.GET("/getauthors", middleware.AuthMiddleware(), userController.GetAuthors)
	r.POST("/returnbook/:book_id", middleware.AuthMiddleware(), userController.ReturnBook)
	r.GET("/searchbook", middleware.AuthMiddleware(), userController.SearchBook)
	r.GET("/getborrowedbooks", middleware.AuthMiddleware(), userController.ListBorrowedBooks)

}
