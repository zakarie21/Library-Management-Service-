package controllers

import (
	"digital-library/models"
	"digital-library/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AdminController struct {
	adminService *services.AdminService
}

func NewAdminController(adminService *services.AdminService) *AdminController {
	return &AdminController{adminService: adminService}
}

// controller (validations) ------> service layer (business logic)------> repository layer (methods that communicate with the database directly)
func (a *AdminController) AddAuthor(ctx *gin.Context) {

	var request models.Author

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := a.adminService.AddAuthor(request)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Author added successfully"})
}

func (a *AdminController) AddBook(ctx *gin.Context) {
	//create a request body
	var req models.Book

	//decode request body into a struct
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	//call the service layer(AddBook)
	err := a.adminService.AddBook(req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	//final response
	ctx.JSON(http.StatusOK, gin.H{"message": "Book added successfully"})
}

func (a *AdminController) DeleteBook(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ID"})
		return
	}

	err = a.adminService.DeleteBook(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete book"})
	}
	c.JSON(http.StatusOK, gin.H{"message": "book deleted succesfully"})

}

func (a *AdminController) UpdateBook(c *gin.Context) {
	// Parse the request payload
	var bookPayload struct {
		ID          uint   `json:"id" binding:"required"`
		AuthorID    uint   `json:"author_id"`
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
		Copies      int    `json:"copies" binding:"required"`
		AuthorName  string `json:"author_name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&bookPayload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Add the book
	book := models.Book{
		Model:       gorm.Model{ID: bookPayload.ID},
		AuthorID:    bookPayload.AuthorID,
		Title:       bookPayload.Title,
		Description: bookPayload.Description,
		Copies:      bookPayload.Copies,
	}

	if book.Copies < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Copies must be greater than 0"})
		return
	} else {
		book.Available = true
	}

	updatedBook, err := a.adminService.UpdateBook(book)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": updatedBook})
}

func (a *AdminController) DeleteUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ID"})
		return
	}

	err = a.adminService.DeleteUser(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete user"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "user deleted succesfully"})

}

func (ctrl *AdminController) ListUsers(c *gin.Context) {
	users, err := ctrl.adminService.GetAllUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"users": users})
}