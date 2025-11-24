package services

import (
	"digital-library/middleware"
	"digital-library/models"
	"digital-library/repositories"
	"digital-library/utils"
	"errors"
)

type UserService interface {
	SignUp(request models.User) error
	Login(username, password string) (string, error)
	GetUserByUserName(username string) (models.User, error)
	Logout(tokenString string) error
	GetAllAuthors() ([]models.Author, error)
	BorrowBook(username string, bookID uint) error
	ReturnBook(bookID uint) error
	SearchBook(query string) ([]models.Book, error)
	ListBorrowedBooks(username string) ([]models.Borrow, error)
}

type userService struct {
	userRepo repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository) UserService {
	return &userService{userRepo: repo}
}

func (s userService) SignUp(request models.User) error {
	// Check if the username is already taken
	_, err := s.userRepo.FindUserByUsername(request.Username)
	if err == nil {
		return errors.New("username already taken")
	}

	// Hash the password
	hash, err := utils.HashPassword(request.Password)
	if err != nil {
		return errors.New("could not hash pasword")
	}

	user := models.User{
		Username: request.Username,
		Password: hash,
		Role:     request.Role,
	}

	err = s.userRepo.AddUser(user)
	if err != nil {
		return errors.New("failed to create user")
	}

	return nil
}

func (s userService) Login(username, password string) (string, error) {
	user, err := s.userRepo.FindUserByUsername(username)
	if err != nil {
		return "", errors.New("user not found")
	}

	err = utils.CompareHashAndPassword(user.Password, password)
	if err != nil {
		return "invalid password", err
	}

	// Generate JWT token
	token, err := middleware.GenerateJWT(user.Username, user.Role)
	if err != nil {
		return "", errors.New("failed to generate token")
	}

	return token, nil
}

func (s userService) GetUserByUserName(username string) (models.User, error) {

	user, err := s.userRepo.FindUserByUsername(username)
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

func (s *userService) Logout(tokenString string) error {
	blacklist := models.BlacklistedToken{
		Token: tokenString,
	}
	err := s.userRepo.AddTokenToBlacklist(blacklist)
	if err != nil {
		return errors.New("failed to add token")
	}

	return nil

}

func (s *userService) GetAllAuthors() ([]models.Author, error) {
	authors, err := s.userRepo.GetAllAuthors() // interacts with the database
	if err != nil {
		return nil, err // error handling
	}
	return authors, nil // returns the list of authors as a slice or returns
}

func (s userService) BorrowBook(username string, bookID uint) error {

	user, err := s.userRepo.FindUserByUsername(username)
	if err != nil {
		return errors.New("user not found")
	}

	book, err := s.userRepo.GetBookByID(bookID)
	if err != nil {
		return errors.New("book not found")
	}

	if book.Copies <= 0 {
		return errors.New("no available copies to borrow")
	}

	book.Copies--
	if book.Copies == 0 {
		book.Available = false
	}

	err = s.userRepo.UpdateBook(book)
	if err != nil {
		return errors.New("failed to update book")
	}

	borrowPopulation := models.Borrow{
		UserID: user.ID,
		BookID: book.ID,
		Status: "borrowed",
	}

	err = s.userRepo.AddBorrowRecord(borrowPopulation)
	if err != nil {
		return errors.New("failed to populate borrow record")
	}

	return nil

}

func (s userService) ReturnBook(bookID uint) error {
	// Fetch the borrow record
	borrow, err := s.userRepo.GetBorrowRecordByBookID(bookID)
	if err != nil {
		return err
	}

	// Update the borrow record status
	err = s.userRepo.ReturnBook(borrow.ID)
	if err != nil {
		return err
	}

	// Fetch the book
	book, err := s.userRepo.GetBookByID(borrow.BookID)
	if err != nil {
		return err
	}

	// Update the book's copies and availability
	book.Copies++
	if book.Copies > 0 {
		book.Available = true
	}

	// Update the book in the database
	err = s.userRepo.UpdateBook(book)
	if err != nil {
		return err
	}

	return nil
}

func (s userService) SearchBook(query string) ([]models.Book, error) {

	book, err := s.userRepo.SearchBook(query)
	if err != nil {
		return []models.Book{}, err
	}

	return book, nil
}

func (s *userService) ListBorrowedBooks(username string) ([]models.Borrow, error) {

	user, err := s.userRepo.FindUserByUsername(username)
	if err != nil {
		return []models.Borrow{}, err
	}

	listOfBooks, err := s.userRepo.ListBorrowedBooks(user.ID)
	if err != nil {
		return []models.Borrow{}, err
	}

	return listOfBooks, nil
}
