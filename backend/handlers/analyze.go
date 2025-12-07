package handlers

import (
	"fmt"
	"io"
	"net/http"
	"plant-disease-backend/models"
	"plant-disease-backend/services"
	"strings"

	"github.com/gin-gonic/gin"
)

// AnalyzeHandler handles image analysis requests
type AnalyzeHandler struct {
	mlService services.MLService
}

// NewAnalyzeHandler creates a new analyze handler
func NewAnalyzeHandler(mlService services.MLService) *AnalyzeHandler {
	return &AnalyzeHandler{
		mlService: mlService,
	}
}

// Handle processes the image analysis request
func (h *AnalyzeHandler) Handle(c *gin.Context) {
	// Parse multipart form
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.AnalysisResponse{
			Success: false,
			Error:   "No image file provided",
		})
		return
	}
	defer file.Close()

	// Validate file type
	contentType := header.Header.Get("Content-Type")
	if !isValidImageType(contentType) {
		c.JSON(http.StatusBadRequest, models.AnalysisResponse{
			Success: false,
			Error:   "Invalid image format. Only JPEG and PNG are supported",
		})
		return
	}

	// Validate file size (max 10MB)
	if header.Size > 10*1024*1024 {
		c.JSON(http.StatusBadRequest, models.AnalysisResponse{
			Success: false,
			Error:   "Image file too large. Maximum size is 10MB",
		})
		return
	}

	// Read image data
	imageData, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AnalysisResponse{
			Success: false,
			Error:   "Failed to read image data",
		})
		return
	}

	fmt.Printf("Received image: %s (%d bytes, %s)\n", header.Filename, header.Size, contentType)

	// For mobile app, we'll use a placeholder URI since the actual file is uploaded
	imageURI := fmt.Sprintf("uploaded://%s", header.Filename)

	// Analyze image using ML service
	result, err := h.mlService.AnalyzeImage(imageData, imageURI)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AnalysisResponse{
			Success: false,
			Error:   fmt.Sprintf("Analysis failed: %v", err),
		})
		return
	}

	// Return successful response
	c.JSON(http.StatusOK, models.AnalysisResponse{
		Success: true,
		Data:    result,
	})
}

// isValidImageType checks if the content type is a valid image format
func isValidImageType(contentType string) bool {
	validTypes := []string{
		"image/jpeg",
		"image/jpg",
		"image/png",
	}

	contentType = strings.ToLower(contentType)
	for _, validType := range validTypes {
		if contentType == validType {
			return true
		}
	}
	return false
}
