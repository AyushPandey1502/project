package handlers

import (
	"net/http"
	"strconv"

	"filevault/internal/services"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	fileService *services.FileService
	userService *services.UserService
}

func NewAdminHandler(fileService *services.FileService, userService *services.UserService) *AdminHandler {
	return &AdminHandler{
		fileService: fileService,
		userService: userService,
	}
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	users, err := h.userService.ListUsers(limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get users"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"users": users})
}

func (h *AdminHandler) ListAllFiles(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	// Get all files with uploader information
	rows, err := h.fileService.GetAllFiles(limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get files"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"files": rows})
}

func (h *AdminHandler) GetSystemStats(c *gin.Context) {
	stats, err := h.fileService.GetSystemStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get system stats"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

func (h *AdminHandler) UpdateUserQuota(c *gin.Context) {
	userID, _ := strconv.Atoi(c.Param("id"))
	
	var req struct {
		Quota int64 `json:"quota" binding:"required"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.userService.UpdateUserQuota(userID, req.Quota)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update quota"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "quota updated successfully"})
}