package handlers

import (
	"io"
	"net/http"
	"os"
	"strconv"

	"filevault/internal/models"
	"filevault/internal/services"

	"github.com/gin-gonic/gin"
)

type FileHandler struct {
	fileService *services.FileService
	userService *services.UserService
}

func NewFileHandler(fileService *services.FileService, userService *services.UserService) *FileHandler {
	return &FileHandler{
		fileService: fileService,
		userService: userService,
	}
}

func (h *FileHandler) Upload(c *gin.Context) {
	userID, _ := c.Get("user_id")

	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid form data"})
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no files provided"})
		return
	}

	var uploadedFiles []interface{}
	var failedCount int

	for _, file := range files {
		// Check storage quota
		if err := h.userService.CheckStorageQuota(userID.(int), file.Size); err != nil {
			c.JSON(http.StatusPaymentRequired, gin.H{"error": err.Error()})
			return
		}

		// Read file content
		src, err := file.Open()
		if err != nil {
			failedCount++
			continue
		}

		content, err := io.ReadAll(src)
		src.Close()
		if err != nil {
			failedCount++
			continue
		}

		// Upload file
		uploadedFile, err := h.fileService.UploadFile(
			userID.(int),
			file.Filename,
			content,
			file.Header.Get("Content-Type"))
		if err != nil {
			failedCount++
			continue
		}

		uploadedFiles = append(uploadedFiles, uploadedFile)
	}

	if len(uploadedFiles) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no files were uploaded successfully", "failed": failedCount})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "files uploaded successfully", "files": uploadedFiles, "failed": failedCount})
}

func (h *FileHandler) List(c *gin.Context) {
	userID, _ := c.Get("user_id")

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	folder := c.Query("folder")

	var files []*models.File
	var err error
	if folder != "" {
		files, err = h.fileService.GetUserFilesInFolder(userID.(int), folder, limit, offset)
	} else {
		files, err = h.fileService.GetUserFiles(userID.(int), limit, offset)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get files"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"files": files})
}

func (h *FileHandler) GetFile(c *gin.Context) {
	userID, _ := c.Get("user_id")
	fileID, _ := strconv.Atoi(c.Param("id"))

	file, err := h.fileService.GetFile(fileID, userID.(int))
	if err != nil {
		// Fallback to user-specific share access
		sharedFile, err2 := h.fileService.GetFileShared(fileID, userID.(int))
		if err2 != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"file": sharedFile})
		return
	}

	c.JSON(http.StatusOK, gin.H{"file": file})
}

func (h *FileHandler) Delete(c *gin.Context) {
	userID, _ := c.Get("user_id")
	fileID, _ := strconv.Atoi(c.Param("id"))

	err := h.fileService.DeleteFile(fileID, userID.(int))
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "file deleted successfully"})
}

func (h *FileHandler) Search(c *gin.Context) {
	userID, _ := c.Get("user_id")
	query := c.Query("q")

	filters := make(map[string]interface{})
	if mimeType := c.Query("mime_type"); mimeType != "" {
		filters["mime_type"] = mimeType
	}
	if minSize := c.Query("min_size"); minSize != "" {
		if size, err := strconv.ParseInt(minSize, 10, 64); err == nil {
			filters["min_size"] = size
		}
	}
	if maxSize := c.Query("max_size"); maxSize != "" {
		if size, err := strconv.ParseInt(maxSize, 10, 64); err == nil {
			filters["max_size"] = size
		}
	}

	files, err := h.fileService.SearchFiles(userID.(int), query, filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "search failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"files": files})
}

func (h *FileHandler) Share(c *gin.Context) {
	userID, _ := c.Get("user_id")
	fileID, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		ShareType string `json:"share_type" binding:"required"` // "public", "private", or "user"
		UserID    int    `json:"user_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify user owns the file
	file, err := h.fileService.GetFile(fileID, userID.(int))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}

	if file.UploaderID != userID.(int) {
		c.JSON(http.StatusForbidden, gin.H{"error": "only file owner can share"})
		return
	}

	if req.ShareType == "public" {
		token, err := h.fileService.CreatePublicShare(fileID, userID.(int))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to enable public sharing"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "File is now public", "file_id": fileID, "share_type": "public", "token": token})
		return
	}

	if req.ShareType == "user" {
		if req.UserID == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id required"})
			return
		}
		if err := h.fileService.ShareWithUser(fileID, userID.(int), req.UserID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to share with user"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "File shared with user", "file_id": fileID, "share_type": "user", "shared_with": req.UserID})
		return
	}

	if err := h.fileService.RemovePublicShare(fileID, userID.(int)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to disable public sharing"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "File is now private", "file_id": fileID, "share_type": "private"})
}

func (h *FileHandler) Download(c *gin.Context) {
	userID, _ := c.Get("user_id")
	fileID, _ := strconv.Atoi(c.Param("id"))

	// Ensure the user has access to the file
	file, err := h.fileService.GetFile(fileID, userID.(int))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}

	// Open file
	f, err := os.Open(file.StoragePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open file"})
		return
	}
	defer f.Close()

	// Best-effort increment
	_ = h.fileService.IncrementDownloadCount(file.ID)

	// Headers and stream
	c.Header("Content-Disposition", "attachment; filename=\""+file.OriginalFilename+"\"")
	c.Header("Content-Type", file.MimeType)
	c.Header("Content-Length", strconv.FormatInt(file.SizeBytes, 10))

	http.ServeContent(c.Writer, c.Request, file.OriginalFilename, file.UpdatedAt, f)
}

func (h *FileHandler) DownloadPublic(c *gin.Context) {
	token := c.Param("token")
	file, err := h.fileService.GetFileByShareToken(token)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "invalid or expired link"})
		return
	}

	f, err := os.Open(file.StoragePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open file"})
		return
	}
	defer f.Close()

	_ = h.fileService.IncrementDownloadCount(file.ID)

	c.Header("Content-Disposition", "attachment; filename=\""+file.OriginalFilename+"\"")
	c.Header("Content-Type", file.MimeType)
	c.Header("Content-Length", strconv.FormatInt(file.SizeBytes, 10))

	http.ServeContent(c.Writer, c.Request, file.OriginalFilename, file.UpdatedAt, f)
}

func (h *FileHandler) GetUserStats(c *gin.Context) {
	userID, _ := c.Get("user_id")

	stats, err := h.fileService.GetUserStats(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get stats"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

func (h *FileHandler) CreateFolder(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var req struct {
		Name       string `json:"name" binding:"required"`
		ParentPath string `json:"parent_path"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	folder, err := h.fileService.CreateFolder(userID.(int), req.Name, req.ParentPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create folder"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"folder": folder})
}

func (h *FileHandler) ListFolders(c *gin.Context) {
	userID, _ := c.Get("user_id")
	folders, err := h.fileService.ListFolders(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list folders"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"folders": folders})
}
