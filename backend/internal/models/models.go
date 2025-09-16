package models

import "time"

type User struct {
	ID           int       `json:"id" db:"id"`
	Username     string    `json:"username" db:"username"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	Role         string    `json:"role" db:"role"`
	StorageUsed  int64     `json:"storage_used" db:"storage_used"`
	StorageQuota int64     `json:"storage_quota" db:"storage_quota"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type File struct {
	ID               int       `json:"id" db:"id"`
	Filename         string    `json:"filename" db:"filename"`
	OriginalFilename string    `json:"original_filename" db:"original_filename"`
	ContentHash      string    `json:"content_hash" db:"content_hash"`
	MimeType         string    `json:"mime_type" db:"mime_type"`
	SizeBytes        int64     `json:"size_bytes" db:"size_bytes"`
	StoragePath      string    `json:"-" db:"storage_path"`
	UploaderID       int       `json:"uploader_id" db:"uploader_id"`
	IsPublic         bool      `json:"is_public" db:"is_public"`
	DownloadCount    int       `json:"download_count" db:"download_count"`
	Tags             []string  `json:"tags" db:"tags"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
	UploaderName     string    `json:"uploader_name,omitempty"`
}

type FileReference struct {
	ID         int       `json:"id" db:"id"`
	UserID     int       `json:"user_id" db:"user_id"`
	FileID     int       `json:"file_id" db:"file_id"`
	Filename   string    `json:"filename" db:"filename"`
	FolderPath string    `json:"folder_path" db:"folder_path"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type Share struct {
	ID         int        `json:"id" db:"id"`
	FileID     int        `json:"file_id" db:"file_id"`
	SharedBy   int        `json:"shared_by" db:"shared_by"`
	SharedWith *int       `json:"shared_with" db:"shared_with"`
	ShareType  string     `json:"share_type" db:"share_type"`
	ShareToken string     `json:"share_token" db:"share_token"`
	ExpiresAt  *time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
}

type Folder struct {
	ID        int       `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Path      string    `json:"path" db:"path"`
	UserID    int       `json:"user_id" db:"user_id"`
	ParentID  *int      `json:"parent_id" db:"parent_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type StorageStats struct {
	TotalStorageUsed    int64   `json:"total_storage_used"`
	OriginalStorageUsed int64   `json:"original_storage_used"`
	StorageSavedBytes   int64   `json:"storage_saved_bytes"`
	StorageSavedPercent float64 `json:"storage_saved_percent"`
	FileCount           int     `json:"file_count"`
	DuplicateFileCount  int     `json:"duplicate_file_count"`
}
