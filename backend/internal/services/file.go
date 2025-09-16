package services

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"

	// "io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"filevault/internal/models"

	"github.com/lib/pq"
)

type FileService struct {
	db         *sql.DB
	uploadPath string
}

func NewFileService(db *sql.DB, uploadPath string) *FileService {
	return &FileService{
		db:         db,
		uploadPath: uploadPath,
	}
}

func (s *FileService) UploadFile(userID int, filename string, content []byte, mimeType string) (*models.File, error) {
	// Calculate content hash for deduplication
	hash := sha256.Sum256(content)
	contentHash := hex.EncodeToString(hash[:])

	// Check if file already exists (deduplication)
	var existingFile models.File
	err := s.db.QueryRow(`
		SELECT id, filename, original_filename, content_hash, mime_type, size_bytes, 
			   storage_path, uploader_id, is_public, download_count, tags, created_at, updated_at
		FROM files WHERE content_hash = $1`, contentHash).Scan(
		&existingFile.ID, &existingFile.Filename, &existingFile.OriginalFilename,
		&existingFile.ContentHash, &existingFile.MimeType, &existingFile.SizeBytes,
		&existingFile.StoragePath, &existingFile.UploaderID, &existingFile.IsPublic,
		&existingFile.DownloadCount, pq.Array(&existingFile.Tags),
		&existingFile.CreatedAt, &existingFile.UpdatedAt)

	if err == nil {
		// File already exists, create reference
		_, err = s.db.Exec(`
			INSERT INTO file_references (user_id, file_id, filename, folder_path) 
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (user_id, file_id, filename, folder_path) DO NOTHING`,
			userID, existingFile.ID, filename, "")
		if err != nil {
			return nil, err
		}
		return &existingFile, nil
	}

	// Validate MIME type against actual content
	detectedType := http.DetectContentType(content)
	// Allow leniency: application/octet-stream and Office docs (often zip-based)
	isOffice := strings.HasPrefix(mimeType, "application/vnd.")
	sameCategory := func(a, b string) bool {
		aSlash := strings.IndexByte(a, '/')
		bSlash := strings.IndexByte(b, '/')
		if aSlash <= 0 || bSlash <= 0 {
			return false
		}
		return a[:aSlash] == b[:bSlash]
	}
	if detectedType != "application/octet-stream" && !(isOffice && strings.HasPrefix(detectedType, "application/zip")) && !sameCategory(mimeType, detectedType) && !isValidMimeType(mimeType, detectedType) {
		return nil, fmt.Errorf("MIME type mismatch: declared %s, detected %s", mimeType, detectedType)
	}

	// Save file to storage
	storagePath := filepath.Join(s.uploadPath, contentHash[:2], contentHash)
	if err := os.MkdirAll(filepath.Dir(storagePath), 0755); err != nil {
		return nil, err
	}

	if err := os.WriteFile(storagePath, content, 0644); err != nil {
		return nil, err
	}

	// Insert file record
	var fileID int
	err = s.db.QueryRow(`
		INSERT INTO files (filename, original_filename, content_hash, mime_type, size_bytes, storage_path, uploader_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		filename, filename, contentHash, mimeType, len(content), storagePath, userID).Scan(&fileID)
	if err != nil {
		os.Remove(storagePath)
		return nil, err
	}

	// Create file reference for user
	_, err = s.db.Exec(`
		INSERT INTO file_references (user_id, file_id, filename, folder_path) 
		VALUES ($1, $2, $3, $4)`,
		userID, fileID, filename, "")
	if err != nil {
		return nil, err
	}

	// Update user storage usage
	_, err = s.db.Exec(`
		UPDATE users SET storage_used = storage_used + $1 WHERE id = $2`,
		len(content), userID)
	if err != nil {
		return nil, err
	}

	// Return the created file
	file := &models.File{
		ID:               fileID,
		Filename:         filename,
		OriginalFilename: filename,
		ContentHash:      contentHash,
		MimeType:         mimeType,
		SizeBytes:        int64(len(content)),
		StoragePath:      storagePath,
		UploaderID:       userID,
		IsPublic:         false,
		DownloadCount:    0,
		Tags:             []string{},
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	return file, nil
}

func (s *FileService) GetUserFiles(userID int, limit, offset int) ([]*models.File, error) {
	rows, err := s.db.Query(`
		SELECT f.id, f.filename, f.original_filename, f.content_hash, f.mime_type, 
			   f.size_bytes, f.uploader_id, f.is_public, f.download_count, COALESCE(f.tags, ARRAY[]::text[]), 
			   f.created_at, f.updated_at, u.username
		FROM files f
		JOIN file_references fr ON f.id = fr.file_id
		JOIN users u ON f.uploader_id = u.id
		WHERE fr.user_id = $1
		ORDER BY f.created_at DESC
		LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []*models.File
	for rows.Next() {
		file := &models.File{}
		err := rows.Scan(&file.ID, &file.Filename, &file.OriginalFilename,
			&file.ContentHash, &file.MimeType, &file.SizeBytes,
			&file.UploaderID, &file.IsPublic, &file.DownloadCount,
			pq.Array(&file.Tags), &file.CreatedAt, &file.UpdatedAt,
			&file.UploaderName)
		if err != nil {
			return nil, err
		}
		files = append(files, file)
	}

	return files, nil
}

// GetUserFilesInFolder returns files for a user filtered by folder_path
func (s *FileService) GetUserFilesInFolder(userID int, folderPath string, limit, offset int) ([]*models.File, error) {
	rows, err := s.db.Query(`
        SELECT f.id, f.filename, f.original_filename, f.content_hash, f.mime_type,
               f.size_bytes, f.uploader_id, f.is_public, f.download_count, COALESCE(f.tags, ARRAY[]::text[]),
               f.created_at, f.updated_at, u.username
        FROM files f
        JOIN file_references fr ON f.id = fr.file_id
        JOIN users u ON f.uploader_id = u.id
        WHERE fr.user_id = $1 AND fr.folder_path = $2
        ORDER BY f.created_at DESC
        LIMIT $3 OFFSET $4`, userID, folderPath, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []*models.File
	for rows.Next() {
		file := &models.File{}
		err := rows.Scan(&file.ID, &file.Filename, &file.OriginalFilename,
			&file.ContentHash, &file.MimeType, &file.SizeBytes,
			&file.UploaderID, &file.IsPublic, &file.DownloadCount,
			pq.Array(&file.Tags), &file.CreatedAt, &file.UpdatedAt,
			&file.UploaderName)
		if err != nil {
			return nil, err
		}
		files = append(files, file)
	}

	return files, nil
}

func (s *FileService) SearchFiles(userID int, query string, filters map[string]interface{}) ([]*models.File, error) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	// Base query
	baseQuery := `
		SELECT DISTINCT f.id, f.filename, f.original_filename, f.content_hash, f.mime_type, 
			   f.size_bytes, f.uploader_id, f.is_public, f.download_count, COALESCE(f.tags, ARRAY[]::text[]), 
			   f.created_at, f.updated_at, u.username
		FROM files f
		JOIN file_references fr ON f.id = fr.file_id
		JOIN users u ON f.uploader_id = u.id
		WHERE fr.user_id = $` + strconv.Itoa(argIndex)
	args = append(args, userID)
	argIndex++

	// Add search query if provided
	if query != "" {
		conditions = append(conditions, `f.filename ILIKE $`+strconv.Itoa(argIndex))
		args = append(args, "%"+query+"%")
		argIndex++
	}

	// Add filters
	if mimeType, ok := filters["mime_type"].(string); ok && mimeType != "" {
		// If it's a prefix like image/, video/, audio/ then do LIKE prefix%
		if strings.Contains(mimeType, "/") {
			if strings.HasSuffix(mimeType, "/") {
				conditions = append(conditions, `f.mime_type LIKE $`+strconv.Itoa(argIndex))
				args = append(args, mimeType+"%")
			} else {
				conditions = append(conditions, `f.mime_type = $`+strconv.Itoa(argIndex))
				args = append(args, mimeType)
			}
			argIndex++
		} else {
			// Treat as category by file extension (lowercased)
			category := strings.ToLower(mimeType)
			var exts []string
			switch category {
			case "audio":
				exts = []string{".mp3", ".wav", ".aac", ".flac", ".ogg", ".m4a", ".wma"}
			case "video":
				exts = []string{".mp4", ".avi", ".mkv", ".mov", ".wmv", ".flv", ".mpeg", ".3gp"}
			case "image":
				exts = []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".tiff", ".svg", ".webp", ".ico"}
			case "document":
				exts = []string{".pdf", ".doc", ".docx", ".ppt", ".pptx", ".xls", ".xlsx", ".odt", ".ods", ".odp"}
			case "text":
				exts = []string{".txt", ".csv", ".log", ".md", ".json", ".xml", ".yaml", ".yml", ".ini"}
			case "archive":
				exts = []string{".zip", ".rar", ".7z", ".tar", ".gz", ".bz2"}
			case "executable":
				exts = []string{".exe", ".bat", ".sh", ".bin", ".apk", ".msi"}
			case "code":
				exts = []string{".c", ".cpp", ".java", ".py", ".js", ".ts", ".php", ".rb", ".go", ".rs", ".cs", ".html", ".css"}
			case "database":
				exts = []string{".db", ".sqlite", ".mdb", ".accdb", ".sql"}
			case "system":
				exts = []string{".dll", ".sys", ".cfg", ".conf", ".iso"}
			}
			if len(exts) > 0 {
				// Build a case-insensitive filename match on original_filename
				patterns := make([]string, 0, len(exts))
				for _, e := range exts {
					patterns = append(patterns, `f.original_filename ILIKE $`+strconv.Itoa(argIndex))
					args = append(args, "%"+e)
					argIndex++
				}
				conditions = append(conditions, "("+strings.Join(patterns, " OR ")+")")
			}
		}
	}

	if minSize, ok := filters["min_size"].(int64); ok && minSize > 0 {
		conditions = append(conditions, `f.size_bytes >= $`+strconv.Itoa(argIndex))
		args = append(args, minSize)
		argIndex++
	}

	if maxSize, ok := filters["max_size"].(int64); ok && maxSize > 0 {
		conditions = append(conditions, `f.size_bytes <= $`+strconv.Itoa(argIndex))
		args = append(args, maxSize)
		argIndex++
	}

	// Build final query
	if len(conditions) > 0 {
		baseQuery += " AND " + strings.Join(conditions, " AND ")
	}
	baseQuery += " ORDER BY f.created_at DESC LIMIT 100"

	rows, err := s.db.Query(baseQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []*models.File
	for rows.Next() {
		file := &models.File{}
		err := rows.Scan(&file.ID, &file.Filename, &file.OriginalFilename,
			&file.ContentHash, &file.MimeType, &file.SizeBytes,
			&file.UploaderID, &file.IsPublic, &file.DownloadCount,
			pq.Array(&file.Tags), &file.CreatedAt, &file.UpdatedAt,
			&file.UploaderName)
		if err != nil {
			return nil, err
		}
		files = append(files, file)
	}

	return files, nil
}

func (s *FileService) GetFile(fileID int, userID int) (*models.File, error) {
	var file models.File
	err := s.db.QueryRow(`
		SELECT f.id, f.filename, f.original_filename, f.content_hash, f.mime_type, 
			   f.size_bytes, f.storage_path, f.uploader_id, f.is_public, f.download_count, 
			   COALESCE(f.tags, ARRAY[]::text[]), f.created_at, f.updated_at, u.username
		FROM files f
		JOIN file_references fr ON f.id = fr.file_id
		JOIN users u ON f.uploader_id = u.id
		WHERE f.id = $1 AND fr.user_id = $2`, fileID, userID).Scan(
		&file.ID, &file.Filename, &file.OriginalFilename,
		&file.ContentHash, &file.MimeType, &file.SizeBytes,
		&file.StoragePath, &file.UploaderID, &file.IsPublic,
		&file.DownloadCount, pq.Array(&file.Tags),
		&file.CreatedAt, &file.UpdatedAt, &file.UploaderName)
	if err != nil {
		return nil, err
	}

	return &file, nil
}

// GetFileShared returns file if explicitly shared with the user
func (s *FileService) GetFileShared(fileID int, userID int) (*models.File, error) {
	var file models.File
	err := s.db.QueryRow(`
        SELECT f.id, f.filename, f.original_filename, f.content_hash, f.mime_type, 
               f.size_bytes, f.storage_path, f.uploader_id, f.is_public, f.download_count, 
               f.tags, f.created_at, f.updated_at, u.username
        FROM files f
        JOIN users u ON f.uploader_id = u.id
        JOIN shares sh ON sh.file_id = f.id AND sh.share_type = 'user' AND sh.shared_with = $2
        WHERE f.id = $1`, fileID, userID).Scan(
		&file.ID, &file.Filename, &file.OriginalFilename,
		&file.ContentHash, &file.MimeType, &file.SizeBytes,
		&file.StoragePath, &file.UploaderID, &file.IsPublic,
		&file.DownloadCount, pq.Array(&file.Tags),
		&file.CreatedAt, &file.UpdatedAt, &file.UploaderName)
	if err != nil {
		return nil, err
	}
	return &file, nil
}

// ShareWithUser creates a user-specific share row
func (s *FileService) ShareWithUser(fileID int, sharedBy int, sharedWith int) error {
	_, err := s.db.Exec(`
        INSERT INTO shares (file_id, shared_by, shared_with, share_type)
        VALUES ($1, $2, $3, 'user')
        ON CONFLICT DO NOTHING`, fileID, sharedBy, sharedWith)
	return err
}

// UnshareWithUser removes a user-specific share row
func (s *FileService) UnshareWithUser(fileID int, sharedBy int, sharedWith int) error {
	_, err := s.db.Exec(`DELETE FROM shares WHERE file_id = $1 AND shared_by = $2 AND shared_with = $3 AND share_type = 'user'`, fileID, sharedBy, sharedWith)
	return err
}

func (s *FileService) DeleteFile(fileID int, userID int) error {
	// Check if user can delete this file (must be uploader)
	var uploaderID int
	err := s.db.QueryRow(`
		SELECT uploader_id FROM files WHERE id = $1`, fileID).Scan(&uploaderID)
	if err != nil {
		return err
	}

	if uploaderID != userID {
		return fmt.Errorf("permission denied: only uploader can delete file")
	}

	// Check reference count
	var refCount int
	err = s.db.QueryRow(`
		SELECT COUNT(*) FROM file_references WHERE file_id = $1`, fileID).Scan(&refCount)
	if err != nil {
		return err
	}

	if refCount > 1 {
		// Just remove the reference
		_, err = s.db.Exec(`
			DELETE FROM file_references WHERE file_id = $1 AND user_id = $2`,
			fileID, userID)
		return err
	}

	// Get file info for cleanup
	var file models.File
	err = s.db.QueryRow(`
		SELECT storage_path, size_bytes FROM files WHERE id = $1`,
		fileID).Scan(&file.StoragePath, &file.SizeBytes)
	if err != nil {
		return err
	}

	// Delete file record and reference (CASCADE will handle references)
	_, err = s.db.Exec(`DELETE FROM files WHERE id = $1`, fileID)
	if err != nil {
		return err
	}

	// Update user storage usage
	_, err = s.db.Exec(`
		UPDATE users SET storage_used = storage_used - $1 WHERE id = $2`,
		file.SizeBytes, userID)
	if err != nil {
		return err
	}

	// Remove physical file
	os.Remove(file.StoragePath)

	return nil
}

// IncrementDownloadCount increases the download_count for a file by 1
func (s *FileService) IncrementDownloadCount(fileID int) error {
	_, err := s.db.Exec(`
        UPDATE files SET download_count = download_count + 1, updated_at = NOW() WHERE id = $1`, fileID)
	return err
}

func (s *FileService) GetUserStats(userID int) (*models.StorageStats, error) {
	var stats models.StorageStats

	// Get user's total storage and file count
	err := s.db.QueryRow(`
		SELECT 
			COALESCE(SUM(f.size_bytes), 0) as total_storage,
			COUNT(DISTINCT f.id) as file_count,
			COUNT(fr.id) - COUNT(DISTINCT f.id) as duplicate_count
		FROM file_references fr
		LEFT JOIN files f ON fr.file_id = f.id
		WHERE fr.user_id = $1`, userID).Scan(
		&stats.TotalStorageUsed, &stats.FileCount, &stats.DuplicateFileCount)
	if err != nil {
		return nil, err
	}

	// Calculate original storage (without deduplication)
	err = s.db.QueryRow(`
		SELECT COALESCE(SUM(f.size_bytes), 0)
		FROM file_references fr
		JOIN files f ON fr.file_id = f.id
		WHERE fr.user_id = $1`, userID).Scan(&stats.OriginalStorageUsed)
	if err != nil {
		return nil, err
	}

	// Calculate savings
	stats.StorageSavedBytes = stats.OriginalStorageUsed - stats.TotalStorageUsed
	if stats.OriginalStorageUsed > 0 {
		stats.StorageSavedPercent = float64(stats.StorageSavedBytes) / float64(stats.OriginalStorageUsed) * 100
	}

	return &stats, nil
}

func (s *FileService) GetAllFiles(limit, offset int) ([]*models.File, error) {
	rows, err := s.db.Query(`
		SELECT f.id, f.filename, f.original_filename, f.content_hash, f.mime_type, 
			   f.size_bytes, f.uploader_id, f.is_public, f.download_count, COALESCE(f.tags, ARRAY[]::text[]), 
			   f.created_at, f.updated_at, u.username
		FROM files f
		JOIN users u ON f.uploader_id = u.id
		ORDER BY f.created_at DESC
		LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []*models.File
	for rows.Next() {
		file := &models.File{}
		err := rows.Scan(&file.ID, &file.Filename, &file.OriginalFilename,
			&file.ContentHash, &file.MimeType, &file.SizeBytes,
			&file.UploaderID, &file.IsPublic, &file.DownloadCount,
			pq.Array(&file.Tags), &file.CreatedAt, &file.UpdatedAt,
			&file.UploaderName)
		if err != nil {
			return nil, err
		}
		files = append(files, file)
	}

	return files, nil
}

func (s *FileService) GetSystemStats() (*models.StorageStats, error) {
	var stats models.StorageStats

	// Get system-wide statistics
	err := s.db.QueryRow(`
		SELECT 
			COALESCE(SUM(f.size_bytes), 0) as total_storage,
			COUNT(DISTINCT f.id) as file_count,
			COUNT(fr.id) - COUNT(DISTINCT f.id) as duplicate_count
		FROM files f
		LEFT JOIN file_references fr ON f.id = fr.file_id`).Scan(
		&stats.TotalStorageUsed, &stats.FileCount, &stats.DuplicateFileCount)
	if err != nil {
		return nil, err
	}

	// Calculate original storage (without deduplication)
	err = s.db.QueryRow(`
		SELECT COALESCE(SUM(f.size_bytes), 0)
		FROM file_references fr
		JOIN files f ON fr.file_id = f.id`).Scan(&stats.OriginalStorageUsed)
	if err != nil {
		return nil, err
	}

	// Calculate savings
	stats.StorageSavedBytes = stats.OriginalStorageUsed - stats.TotalStorageUsed
	if stats.OriginalStorageUsed > 0 {
		stats.StorageSavedPercent = float64(stats.StorageSavedBytes) / float64(stats.OriginalStorageUsed) * 100
	}

	return &stats, nil
}

func isValidMimeType(declared, detected string) bool {
	// Get file extension from declared MIME type
	exts, _ := mime.ExtensionsByType(declared)
	if len(exts) == 0 {
		return false
	}

	// Check if detected type is compatible
	detectedExts, _ := mime.ExtensionsByType(detected)
	if len(detectedExts) == 0 {
		return strings.HasPrefix(detected, "application/") // Allow unknown application types
	}

	// Check for overlap in extensions
	for _, declaredExt := range exts {
		for _, detectedExt := range detectedExts {
			if declaredExt == detectedExt {
				return true
			}
		}
	}

	return false
}

func (s *FileService) GetFileByShareToken(token string) (*models.File, error) {
	var file models.File
	err := s.db.QueryRow(`
		SELECT f.id, f.filename, f.original_filename, f.content_hash, f.mime_type, 
		       f.size_bytes, f.storage_path, f.uploader_id, f.is_public, f.download_count, 
		       f.tags, f.created_at, f.updated_at, u.username
		FROM shares sh
		JOIN files f ON f.id = sh.file_id
		JOIN users u ON f.uploader_id = u.id
		WHERE sh.share_type = 'public' AND sh.share_token = $1
	`, token).Scan(
		&file.ID, &file.Filename, &file.OriginalFilename,
		&file.ContentHash, &file.MimeType, &file.SizeBytes,
		&file.StoragePath, &file.UploaderID, &file.IsPublic,
		&file.DownloadCount, pq.Array(&file.Tags),
		&file.CreatedAt, &file.UpdatedAt, &file.UploaderName,
	)
	if err != nil {
		return nil, err
	}
	return &file, nil
}

func (s *FileService) CreatePublicShare(fileID int, sharedBy int) (string, error) {
	// generate random token
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	token := hex.EncodeToString(buf)
	_, err := s.db.Exec(`
		INSERT INTO shares (file_id, shared_by, share_type, share_token)
		VALUES ($1, $2, 'public', $3)
		ON CONFLICT DO NOTHING
	`, fileID, sharedBy, token)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (s *FileService) RemovePublicShare(fileID int, sharedBy int) error {
	_, err := s.db.Exec(`DELETE FROM shares WHERE file_id = $1 AND shared_by = $2 AND share_type = 'public'`, fileID, sharedBy)
	return err
}

func (s *FileService) CreateFolder(userID int, name string, parentPath string) (*models.Folder, error) {
	fullPath := strings.TrimSuffix(parentPath, "/")
	if fullPath == "" {
		fullPath = name
	} else {
		fullPath = fullPath + "/" + name
	}
	var folder models.Folder
	err := s.db.QueryRow(`
		INSERT INTO folders (name, path, user_id)
		VALUES ($1, $2, $3)
		RETURNING id, name, path, user_id, parent_id, created_at`, name, fullPath, userID).Scan(
		&folder.ID, &folder.Name, &folder.Path, &folder.UserID, &folder.ParentID, &folder.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &folder, nil
}

func (s *FileService) ListFolders(userID int) ([]*models.Folder, error) {
	rows, err := s.db.Query(`SELECT id, name, path, user_id, parent_id, created_at FROM folders WHERE user_id = $1 ORDER BY path`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*models.Folder
	for rows.Next() {
		f := &models.Folder{}
		if err := rows.Scan(&f.ID, &f.Name, &f.Path, &f.UserID, &f.ParentID, &f.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, f)
	}
	return result, nil
}
