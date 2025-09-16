package services

import (
	"database/sql"
	"fmt"

	"filevault/internal/models"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	db *sql.DB
}

func NewUserService(db *sql.DB) *UserService {
	return &UserService{db: db}
}

func (s *UserService) CreateUser(username, email, password string) (*models.User, error) {
	// Check if user already exists
	var existingID int
	err := s.db.QueryRow("SELECT id FROM users WHERE username = $1 OR email = $2", username, email).Scan(&existingID)
	if err == nil {
		return nil, fmt.Errorf("user already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Insert user
	var user models.User
	err = s.db.QueryRow(`
		INSERT INTO users (username, email, password_hash) 
		VALUES ($1, $2, $3) 
		RETURNING id, username, email, role, storage_used, storage_quota, created_at, updated_at`,
		username, email, string(hashedPassword)).Scan(
		&user.ID, &user.Username, &user.Email, &user.Role,
		&user.StorageUsed, &user.StorageQuota, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *UserService) GetUserByCredentials(username, password string) (*models.User, error) {
	var user models.User
	err := s.db.QueryRow(`
		SELECT id, username, email, password_hash, role, storage_used, storage_quota, created_at, updated_at
		FROM users WHERE username = $1 OR email = $1`, username).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.Role,
		&user.StorageUsed, &user.StorageQuota, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	return &user, nil
}

func (s *UserService) GetUserByID(id int) (*models.User, error) {
	var user models.User
	err := s.db.QueryRow(`
		SELECT id, username, email, role, storage_used, storage_quota, created_at, updated_at
		FROM users WHERE id = $1`, id).Scan(
		&user.ID, &user.Username, &user.Email, &user.Role,
		&user.StorageUsed, &user.StorageQuota, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *UserService) CheckStorageQuota(userID int, additionalSize int64) error {
	var user models.User
	err := s.db.QueryRow(`
		SELECT storage_used, storage_quota FROM users WHERE id = $1`,
		userID).Scan(&user.StorageUsed, &user.StorageQuota)
	if err != nil {
		return err
	}

	if user.StorageUsed+additionalSize > user.StorageQuota {
		return fmt.Errorf("storage quota exceeded: %d/%d bytes", 
			user.StorageUsed+additionalSize, user.StorageQuota)
	}

	return nil
}

func (s *UserService) ListUsers(limit, offset int) ([]*models.User, error) {
	rows, err := s.db.Query(`
		SELECT id, username, email, role, storage_used, storage_quota, created_at, updated_at
		FROM users ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		user := &models.User{}
		err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.Role,
			&user.StorageUsed, &user.StorageQuota, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

func (s *UserService) UpdateUserQuota(userID int, newQuota int64) error {
	_, err := s.db.Exec(`
		UPDATE users SET storage_quota = $1, updated_at = NOW() WHERE id = $2`,
		newQuota, userID)
	return err
}