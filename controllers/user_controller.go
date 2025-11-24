package controllers

import (
	"digital-library/models"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"digital-library/services"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService services.UserService
}

func NewUserController(service services.UserService) *UserController {
	return &UserController{userService: service}
}

func (u *UserController) Register(c *gin.Context) {
	var req models.User

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := u.userService.SignUp(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Registration successful"})
}

func (u *UserController) Login(c *gin.Context) {
	var req models.User

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tokenString, err := u.userService.Login(req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": tokenString, "message": "Login successful"})
}

func (u *UserController) GetUserByUsername(c *gin.Context) {

	username := c.Query("username")

	user, err := u.userService.GetUserByUserName(username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	user.Password = ""

	c.JSON(http.StatusOK, gin.H{"user": user})
}

func (u *UserController) Logout(c *gin.Context) {
	tokenWithBearer := c.GetHeader("Authorization")
	if tokenWithBearer == "" {
		c.JSON(401, gin.H{"error": "Authorization header is missing"})
		return
	}

	parts := strings.Split(tokenWithBearer, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token format"})
		c.Abort()
		return
	}
	tokenString := parts[1]

	err := u.userService.Logout(tokenString)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": tokenString, "message": "Logout successful"})
}

func (u *UserController) GetAuthors(c *gin.Context) {
	authors, err := u.userService.GetAllAuthors()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"authors": authors})
}

func (u *UserController) BorrowBook(c *gin.Context) {
	username := c.GetString("username")
	if username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username is missing"})
		return
	}

	book := c.Param("bookID")
	bookID, err := strconv.Atoi(book)
	if err != nil {
		fmt.Println(err)
		fmt.Println(book)
		c.JSON(http.StatusBadRequest, gin.H{"error": err})
		return

	}

	err = u.userService.BorrowBook(username, uint(bookID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Book borrowed successfully"})

}

func (u *UserController) ReturnBook(c *gin.Context) {
	bookID := c.Param("book_id")
	bookIDInt, err := strconv.Atoi(bookID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err})
		return

	}

	err = u.userService.ReturnBook(uint(bookIDInt))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "book returned successfully"})
}

func (u *UserController) SearchBook(c *gin.Context) {
	searchQuery := c.Query("query")
	if searchQuery == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title or description must be provided"})
		return
	}

	books, err := u.userService.SearchBook(searchQuery)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Search is successful", "books": books})
}

func (u *UserController) ListBorrowedBooks(c *gin.Context) {

	username := c.GetString("username")

	borrowedbooks, err := u.userService.ListBorrowedBooks(username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": borrowedbooks})

}
