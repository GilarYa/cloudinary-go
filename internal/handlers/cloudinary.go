package handlers

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"cloudinary-app/internal/services"

	"github.com/gin-gonic/gin"
)

type CloudinaryHandler struct {
	cloudinaryService *services.CloudinaryService
}

func NewCloudinaryHandler(cloudinaryService *services.CloudinaryService) *CloudinaryHandler {
	return &CloudinaryHandler{
		cloudinaryService: cloudinaryService,
	}
}

func (h *CloudinaryHandler) UploadImage(c *gin.Context) {
	// Debug log
	fmt.Println("=== Upload Image Request ===")
	fmt.Printf("Content-Type: %s\n", c.GetHeader("Content-Type"))

	file, header, err := c.Request.FormFile("image")
	if err != nil {
		fmt.Printf("Error getting form file: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "No image file provided"})
		return
	}
	defer file.Close()

	fmt.Printf("File received: %s, Size: %d\n", header.Filename, header.Size)

	folder := c.PostForm("folder")
	if folder == "" {
		folder = "uploads"
	}

	filename := strings.TrimSuffix(header.Filename, "."+getFileExtension(header.Filename))

	result, err := h.cloudinaryService.UploadImage(c.Request.Context(), file, filename, folder)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Image uploaded successfully",
		"data":    result,
	})
}

func (h *CloudinaryHandler) UploadVideo(c *gin.Context) {
	file, header, err := c.Request.FormFile("video")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No video file provided"})
		return
	}
	defer file.Close()

	folder := c.PostForm("folder")
	if folder == "" {
		folder = "videos"
	}

	filename := strings.TrimSuffix(header.Filename, "."+getFileExtension(header.Filename))

	result, err := h.cloudinaryService.UploadVideo(c.Request.Context(), file, filename, folder)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Video uploaded successfully",
		"data":    result,
	})
}

func (h *CloudinaryHandler) TransformImage(c *gin.Context) {
	publicID := c.Param("publicId")
	if publicID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Public ID is required"})
		return
	}

	// Decode URL encoding untuk handle folder/subfolder
	decodedPublicID, err := url.QueryUnescape(publicID)
	if err != nil {
		fmt.Printf("Error decoding public ID: %v\n", err)
		decodedPublicID = publicID // fallback ke original
	}

	fmt.Printf("=== Transform Image Request ===\n")
	fmt.Printf("Original Public ID: %s\n", publicID)
	fmt.Printf("Decoded Public ID: %s\n", decodedPublicID)

	var options services.TransformOptions

	if width := c.Query("width"); width != "" {
		if w, err := strconv.Atoi(width); err == nil {
			options.Width = w
		}
	}

	if height := c.Query("height"); height != "" {
		if h, err := strconv.Atoi(height); err == nil {
			options.Height = h
		}
	}

	options.Crop = c.Query("crop")
	options.Quality = c.Query("quality")
	options.Format = c.Query("format")
	options.Effect = c.Query("effect")

	fmt.Printf("Transform options: %+v\n", options)

	transformedURL, err := h.cloudinaryService.GetTransformedURL(decodedPublicID, options)
	if err != nil {
		fmt.Printf("Transform error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	fmt.Printf("Transform successful: %s\n", transformedURL)
	c.JSON(http.StatusOK, gin.H{
		"message":         "Image transformed successfully",
		"transformed_url": transformedURL,
	})
}

// TransformImageByBody handles transform request with public ID in request body
func (h *CloudinaryHandler) TransformImageByBody(c *gin.Context) {
	var request struct {
		PublicID string `json:"public_id" binding:"required"`
		Width    int    `json:"width,omitempty"`
		Height   int    `json:"height,omitempty"`
		Crop     string `json:"crop,omitempty"`
		Quality  string `json:"quality,omitempty"`
		Format   string `json:"format,omitempty"`
		Effect   string `json:"effect,omitempty"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fmt.Printf("=== Transform Image By Body Request ===\n")
	fmt.Printf("Public ID: %s\n", request.PublicID)
	fmt.Printf("Transform options: %+v\n", request)

	options := services.TransformOptions{
		Width:   request.Width,
		Height:  request.Height,
		Crop:    request.Crop,
		Quality: request.Quality,
		Format:  request.Format,
		Effect:  request.Effect,
	}

	transformedURL, err := h.cloudinaryService.GetTransformedURL(request.PublicID, options)
	if err != nil {
		fmt.Printf("Transform error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	fmt.Printf("Transform successful: %s\n", transformedURL)
	c.JSON(http.StatusOK, gin.H{
		"message":         "Image transformed successfully",
		"transformed_url": transformedURL,
	})
}

func (h *CloudinaryHandler) DeleteAsset(c *gin.Context) {
	// Ambil public ID dari URL path, decode URL encoding
	publicID := c.Param("publicId")
	resourceType := c.Query("resource_type")

	// Decode URL encoding
	decodedPublicID, err := url.QueryUnescape(publicID)
	if err != nil {
		fmt.Printf("Error decoding public ID: %v\n", err)
		decodedPublicID = publicID // fallback ke original
	}

	// Debug log
	fmt.Printf("=== Delete Asset Request ===\n")
	fmt.Printf("Original Public ID: %s\n", publicID)
	fmt.Printf("Decoded Public ID: %s\n", decodedPublicID)
	fmt.Printf("Resource Type: %s\n", resourceType)

	if decodedPublicID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Public ID is required"})
		return
	}

	if resourceType == "" {
		resourceType = "image"
	}

	err = h.cloudinaryService.DeleteAsset(c.Request.Context(), decodedPublicID, resourceType)
	if err != nil {
		fmt.Printf("Delete error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	fmt.Printf("Delete successful for: %s\n", decodedPublicID)
	c.JSON(http.StatusOK, gin.H{
		"message": "Asset deleted successfully",
	})
}

// DeleteAssetByBody handles delete request with public ID in request body
func (h *CloudinaryHandler) DeleteAssetByBody(c *gin.Context) {
	var request struct {
		PublicID     string `json:"public_id" binding:"required"`
		ResourceType string `json:"resource_type"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Debug log
	fmt.Printf("=== Delete Asset By Body Request ===\n")
	fmt.Printf("Public ID: %s\n", request.PublicID)
	fmt.Printf("Resource Type: %s\n", request.ResourceType)

	if request.ResourceType == "" {
		request.ResourceType = "image"
	}

	err := h.cloudinaryService.DeleteAsset(c.Request.Context(), request.PublicID, request.ResourceType)
	if err != nil {
		fmt.Printf("Delete error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	fmt.Printf("Delete successful for: %s\n", request.PublicID)
	c.JSON(http.StatusOK, gin.H{
		"message": "Asset deleted successfully",
	})
}

func (h *CloudinaryHandler) ListAssets(c *gin.Context) {
	resourceType := c.Query("resource_type")
	if resourceType == "" {
		resourceType = "image"
	}

	maxResults := 20
	if max := c.Query("max_results"); max != "" {
		if m, err := strconv.Atoi(max); err == nil && m > 0 && m <= 100 {
			maxResults = m
		}
	}

	// Debug log
	fmt.Printf("=== List Assets Request ===\n")
	fmt.Printf("Resource Type: %s\n", resourceType)
	fmt.Printf("Max Results: %d\n", maxResults)

	assets, err := h.cloudinaryService.ListAssets(c.Request.Context(), resourceType, maxResults)
	if err != nil {
		fmt.Printf("List assets error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if assetsSlice, ok := assets.([]interface{}); ok {
		fmt.Printf("Assets found: %d\n", len(assetsSlice))
	} else {
		fmt.Printf("Assets found: unknown type\n")
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Assets retrieved successfully",
		"data":    assets,
	})
}

func (h *CloudinaryHandler) GetAssetInfo(c *gin.Context) {
	publicID := c.Param("publicId")
	resourceType := c.Query("resource_type")

	if publicID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Public ID is required"})
		return
	}

	if resourceType == "" {
		resourceType = "image"
	}

	asset, err := h.cloudinaryService.GetAssetInfo(c.Request.Context(), publicID, resourceType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Asset info retrieved successfully",
		"data":    asset,
	})
}

func getFileExtension(filename string) string {
	parts := strings.Split(filename, ".")
	if len(parts) > 1 {
		return parts[len(parts)-1]
	}
	return ""
}
