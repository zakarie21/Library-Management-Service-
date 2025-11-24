package services

import (
	"digital-library/models"
	"digital-library/repositories"
	"errors"
)

var ErrUserNotFound = errors.New("user not found")

type AdminService struct {
	adminRepo *repositories.AdminRepository
}

func NewAdminService(adminRepo *repositories.AdminRepository) *AdminService {
	return &AdminService{adminRepo: adminRepo}
}

func (s AdminService) AddAuthor(author models.Author) error {

	err := s.adminRepo.AddAuthor(author)
	if err != nil {
		return err
	}

	return nil
}

func (s AdminService) AddBook(book models.Book) error {
	//call a db method that adds the book to the book tab
	err := s.adminRepo.AddBook(book)
	if err != nil {
		return err
	}

	return nil
}

func (s AdminService) DeleteBook(id uint) error {
	return s.adminRepo.DeleteBookByID(id)
}

func (s *AdminService) UpdateBook(book models.Book) (models.Book, error) {
	author, err := s.adminRepo.AuthorExists(book.AuthorName)
	if err != nil {
		return models.Book{}, err
	}
	book.AuthorID = author.ID

	updatedBook, err := s.adminRepo.UpdateBook(book)
	if err != nil {
		return models.Book{}, err
	}

	return updatedBook, nil
}

func (s AdminService) DeleteUser(id uint) error {
	return s.adminRepo.DeleteUserByID(id)
}

func (service *AdminService) GetAllUsers() ([]models.User, error) {
	return service.adminRepo.GetAllUsers()
}