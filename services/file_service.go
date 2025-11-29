package services

import (
	"encoding/json"
	"fmt"
	"go-lyra-management/config"
	"go-lyra-management/models"
	"go-lyra-management/utils"
	"mime/multipart"

	"gorm.io/gorm"
)

func ValidateGalleryFileType(file *multipart.FileHeader) error {
	fileType := file.Header.Get("Content-Type")
	allowedTypes := []string{
		// Gambar
		"image/jpeg",
		"image/png",
		"image/webp",
		"video/mp4",
	}

	for _, t := range allowedTypes {
		if t == fileType {
			return nil
		}
	}
	return fmt.Errorf("invalid file type: %s", fileType)
}

func ParseGalleryMetadata(dataStr string) (models.Gallery, map[string]interface{}, error) {
	var input models.Gallery
	var metadata map[string]interface{}

	if dataStr == "" {
		return input, nil, fmt.Errorf("JSON metadata (data) is required")
	}

	if err := json.Unmarshal([]byte(dataStr), &input); err != nil {
		return input, nil, fmt.Errorf("invalid JSON format: %w", err)
	}

	if err := json.Unmarshal([]byte(dataStr), &metadata); err != nil {
		return input, nil, fmt.Errorf("invalid JSON metadata: %w", err)
	}

	return input, metadata, nil
}

func SaveGalleryWithFile(tx *gorm.DB, file *multipart.FileHeader, input models.Gallery) (string, error) {
	// Buka file
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	newFileName := utils.GenerateUniqueFileName(input.GalleryableType, file.Filename)

	filePath := fmt.Sprintf("%s/%s/%s/%s", config.GCSEnv, config.GCSProperties, input.GalleryableType, newFileName)

	url, err := UploadToGCS(src, filePath, file.Header.Get("Content-Type"))
	if err != nil {
		return "", fmt.Errorf("failed to save gallery: %w", err)
	}

	publicURL := fmt.Sprintf("https://storage.googleapis.com/%s/%s", config.GCSBucket, filePath)

	// Simpan ke DB
	newDocument := models.Gallery{
		GalleryableID:   input.GalleryableID,
		GalleryableType: input.GalleryableType,
		FilePath:        publicURL,
		FileType:        file.Header.Get("Content-Type"),
		Title:           input.Title,
		Description:     input.Description,
		CtaText:         input.CtaText,
		CtaUrl:          input.CtaUrl,
		Order:           input.Order,
		IsThumbnail:     input.IsThumbnail,
		IsLogo:          input.IsLogo,
	}

	if _, err := Save(newDocument, tx); err != nil {
		return "", fmt.Errorf("failed to save gallery: %w", err)
	}

	return url, nil
}
