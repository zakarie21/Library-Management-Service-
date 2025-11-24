package repositories

import (
	"digital-library/config"
	"digital-library/models"
	"time"
)

type UserRepository interface {
	FindUserByUsername(username string) (models.User, error)
	AddUser(user models.User) error
	AddTokenToBlacklist(tokenString models.BlacklistedToken) error
	GetAllAuthors() ([]models.Author, error)
	AddBorrowRecord(borrowPopulation models.Borrow) error
	GetBookByID(id uint) (models.Book, error)
	UpdateBook(book models.Book) error
	ReturnBook(borrowID uint) error
	UpdateBorrowRecord(userID uint, bookID uint) error
	SearchBook(query string) ([]models.Book, error)
	ListBorrowedBooks(UserID uint) ([]models.Borrow, error)
	GetBorrowRecordByBookID(bookID uint) (models.Borrow, error)
}

type userRepository struct{}

func NewUserRepository() UserRepository {
	return &userRepository{}
}

func (r *userRepository) FindUserByUsername(username string) (models.User, error) {
	var existingUser models.User

	if err := config.DB.Where("username = ?", username).First(&existingUser).Error; err != nil {
		return models.User{}, err
	}
	return existingUser, nil
}

func (r *userRepository) AddUser(user models.User) error {
	return config.DB.Create(&user).Error
}

func (r *userRepository) AddTokenToBlacklist(tokenString models.BlacklistedToken) error {
	return config.DB.Create(&tokenString).Error
}

func (r *userRepository) GetAllAuthors() ([]models.Author, error) {
	var authors []models.Author

	err := config.DB.Find(&authors).Error
	if err != nil {
		return nil, err
	}

	return authors, nil
}

func (r *userRepository) AddBorrowRecord(borrowPopulation models.Borrow) error {
	return config.DB.Create(&borrowPopulation).Error
}

func (r *userRepository) GetBookByID(id uint) (models.Book, error) {
	var book models.Book

	// Retrieve the book by ID
	if err := config.DB.Where("id = ?", id).First(&book).Error; err != nil {
		return models.Book{}, err
	}
	return book, nil
}

func (r *userRepository) UpdateBook(book models.Book) error {
	// Update the book record in the database
	if err := config.DB.Save(book).Error; err != nil {
		return err
	}
	return nil
}

func (r *userRepository) UpdateBorrowRecord(userID uint, bookID uint) error {
	var borrow models.Borrow
	if err := config.DB.Where("user_id = ? AND book_id = ?", userID, bookID).First(&borrow).Error; err != nil {
		return err
	}

	borrow.Status = "returned"
	borrow.UpdatedAt = time.Now()
	if err := config.DB.Save(borrow).Error; err != nil {
		return err
	}

	return nil
}

func (r *userRepository) ReturnBook(borrowID uint) error {
	return config.DB.Model(&models.Borrow{}).Where("id = ?", borrowID).Update("status", "returned").Error
}

func (r *userRepository) SearchBook(query string) ([]models.Book, error) {
	var books []models.Book

	err := config.DB.Where("title ILIKE ? OR description ILIKE ?", "%"+query+"%", "%"+query+"%").Find(&books).Error
	if err != nil {
		return nil, err
	}

	return books, nil
}

func (r *userRepository) ListBorrowedBooks(UserID uint) ([]models.Borrow, error) {
	var existingBook []models.Borrow

	if err := config.DB.Where("user_id = ? AND status = ?", UserID, "borrowed").Find(&existingBook).Error; err != nil {
		return []models.Borrow{}, err
	}

	return existingBook, nil
}

func (r *userRepository) GetBorrowRecordByBookID(bookID uint) (models.Borrow, error) {
	var borrow models.Borrow
	if err := config.DB.Where("book_id = ?", bookID).First(&borrow).Error; err != nil {
		return models.Borrow{}, err
	}
	return borrow, nil
}
