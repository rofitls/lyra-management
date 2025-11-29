package controllers

import (
	"context"
	"fmt"
	"go-lyra-management/config"
	"go-lyra-management/constant"
	"go-lyra-management/dto"
	"go-lyra-management/models"
	"go-lyra-management/services"
	"go-lyra-management/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func UploadGallery(c *gin.Context) {
	form, err := c.MultipartForm()
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid multipart form", err.Error())
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		utils.Error(c, http.StatusBadRequest, "At least one file is required", nil)
		return
	}

	// Ambil metadata JSON
	input, metadata, err := services.ParseGalleryMetadata(c.PostForm("data"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid JSON metadata", err.Error())
		return
	}

	var savedFiles []string
	userID, ok := c.Get("user_id")
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "User ID not found", nil)
		return
	}
	ctx := context.WithValue(c.Request.Context(), utils.UserIDKey, userID)

	db := config.DB
	err = services.WithTransaction(db.WithContext(ctx), func(tx *gorm.DB) error {
		for _, file := range files {
			// Validasi file
			if err := services.ValidateGalleryFileType(file); err != nil {
				return err
			}

			// Upload + save DB
			url, err := services.SaveGalleryWithFile(tx, file, input)
			if err != nil {
				return err
			}
			savedFiles = append(savedFiles, url)
		}
		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "Transaction failed", err.Error())
		return
	}

	utils.Success(c, constant.GalleryConst+constant.SuccessUpload, dto.ResponseFile{
		Metadata: metadata,
		FilePath: savedFiles,
	})
}

func UpdateGallery(c *gin.Context) {
	var id = c.Param("id")
	_, err := c.MultipartForm()
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid multipart form", err.Error())
		return
	}

	// Ambil metadata JSON
	input, metadata, err := services.ParseGalleryMetadata(c.PostForm("data"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid JSON metadata", err.Error())
		return
	}

	userID, ok := c.Get("user_id")
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "User ID not found", nil)
		return
	}
	ctx := context.WithValue(c.Request.Context(), utils.UserIDKey, userID)
	var existing models.Gallery
	db := config.DB
	err = services.WithTransaction(db.WithContext(ctx), func(tx *gorm.DB) error {

		existing, err = services.GetById[models.Gallery](utils.ParseUintParam(id), c)

		file, err := c.FormFile("files")
		if err == nil {
			src, _ := file.Open()
			defer src.Close()

			// 🔹 Hapus file lama di GCS sebelum replace
			if input.FilePath != "" {
				bucket, object, parseErr := services.ExtractBucketAndObject(input.FilePath)
				if parseErr == nil {
					delErr := services.DeleteFileFromGCS(bucket, object)
					if delErr != nil {
						fmt.Println("⚠️ gagal hapus file lama:", delErr)
					}
				} else {
					fmt.Println("⚠️ gagal parse file lama:", parseErr)
				}
			}

			// pakai helper generate nama unik
			newFileName := utils.GenerateUniqueFileName(input.GalleryableType, file.Filename)
			filePath := fmt.Sprintf("%s/%s/%s/%s", config.GCSEnv, config.GCSProperties, input.GalleryableType, newFileName)

			url, err := services.UploadToGCS(src, filePath, file.Header.Get("Content-Type"))
			if err != nil {
				return err
			}

			publicURL := fmt.Sprintf("https://storage.googleapis.com/%s/%s", config.GCSBucket, url)

			existing.FilePath = publicURL
			existing.FileType = file.Header.Get("Content-Type")

		}

		existing.Title = input.Title
		existing.Description = input.Description

		if input.IsThumbnail || !input.IsThumbnail {
			existing.IsThumbnail = input.IsThumbnail
		}

		if input.IsLogo || !input.IsLogo {
			existing.IsLogo = input.IsLogo
		}

		existing, err = services.Update[models.Gallery](existing, existing, tx)

		return nil
	})

	// Respon sukses
	utils.Success(c, "Files uploaded successfully", gin.H{
		"metadata":   metadata,
		"file_paths": existing,
	})
}

func SoftDeleteGallery(c *gin.Context) {
	id := c.Param("id")
	err := services.WithTransaction(config.DB, func(tx *gorm.DB) error {
		var existing models.Gallery
		existing, err := services.GetById[models.Gallery](utils.ParseUintParam(id), c)
		if err != nil {
			return err
		}

		existing.IsDeleted = true
		existing.IsActive = false
		_, err = services.Update[models.Gallery](existing, existing, tx)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Transaction failed", utils.ParseDBError(err))
		return
	}
	utils.Success(c, constant.GalleryConst+constant.SuccessDelete, nil)

}

func ActiveInactiveGallery(c *gin.Context) {
	id := c.Param("id")
	status := c.Param("status")
	err := services.WithTransaction(config.DB, func(tx *gorm.DB) error {
		var existing models.Gallery
		existing, err := services.GetById[models.Gallery](utils.ParseUintParam(id), c)
		if err != nil {
			return err
		}

		if status == "active" {
			existing.IsActive = true
		} else if status == "inactive" {
			existing.IsActive = false
		}

		_, err = services.Update[models.Gallery](existing, existing, tx)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Transaction failed", utils.ParseDBError(err))
		return
	}
	utils.Success(c, constant.GalleryConst+" "+utils.TernaryString(status == "active", func() string { return constant.SuccessActive }, func() string { return constant.SuccessInactive }), nil)

}

func GetGalleryByGalleryableType(c *gin.Context) {
	typeParam := c.Param("type")
	item, _ := services.GetWhereFind[models.Gallery]("galleryable_type = ? AND is_deleted = ?", typeParam, false)
	utils.Success(c, constant.GalleryConst+" "+constant.SuccessFetch, item)
}

func GetGallery(id uint, typeParam string) []models.Gallery {
	var Gallerys []models.Gallery
	if err := config.DB.Where("Galleryable_id = ? AND Galleryable_type = ? AND is_deleted = ? AND is_thumbnail = ? AND is_logo = ?", id, typeParam, false, false, false).Find(&Gallerys).Error; err != nil {

	}
	return Gallerys
}

func GetThumbnail(id uint, typeParam string) []models.Gallery {
	var Gallerys []models.Gallery
	if err := config.DB.
		Where("Galleryable_id = ? AND Galleryable_type = ? AND is_deleted = ? AND is_thumbnail = ?", id, typeParam, false, true).
		Order("is_active DESC").
		Find(&Gallerys).
		Error; err != nil {

	}
	return Gallerys
}

func GetThumbnailPublic(id uint, typeParam string) models.Gallery {
	var Gallerys models.Gallery
	if err := config.DB.Where("Galleryable_id = ? AND Galleryable_type = ? AND is_deleted = ? AND is_thumbnail = ? AND is_active = ?", id, typeParam, false, true, true).Find(&Gallerys).Error; err != nil {

	}
	return Gallerys
}

func GetLogo(id uint, typeParam string) []models.Gallery {
	var Gallerys []models.Gallery
	if err := config.DB.Where("Galleryable_id = ? AND Galleryable_type = ? AND is_deleted = ? AND is_logo = ?", id, typeParam, false, true).
		Find(&Gallerys).
		Order("is_active DESC").
		Error; err != nil {

	}
	return Gallerys
}

func GetLogoPublic(id uint, typeParam string) models.Gallery {
	var Gallerys models.Gallery
	if err := config.DB.Where("Galleryable_id = ? AND Galleryable_type = ? AND is_deleted = ? AND is_logo = ? AND is_active = ?", id, typeParam, false, true, true).Find(&Gallerys).Error; err != nil {

	}
	return Gallerys
}

func GetGalleryPublic(id uint, typeParam string) []models.Gallery {
	var Gallerys []models.Gallery
	if err := config.DB.Where("Galleryable_id = ? AND Galleryable_type = ? AND is_deleted = ? AND is_active = ? AND is_thumbnail = ? AND is_logo = ?", id, typeParam, false, true, false, false).
		Order("order_ asc").
		Find(&Gallerys).
		Error; err != nil {

	}
	return Gallerys
}

func GetGalleryByGalleryableTypePublic(typeParam string) []models.Gallery {
	var Gallerys []models.Gallery
	if err := config.DB.Where("Galleryable_type = ? AND is_deleted = ? AND is_active = ? AND is_thumbnail = ? AND is_logo = ?", typeParam, false, true, false, false).
		Order("order_ asc").
		Find(&Gallerys).
		Error; err != nil {

	}
	return Gallerys
}

func SoftDeleteGalleryByContent(id uint, typeParam string, tx *gorm.DB) error {
	var Gallerys []models.Gallery
	if err := tx.Where("Galleryable_id = ? AND Galleryable_type = ?", id, typeParam).Find(&Gallerys).Error; err != nil {
		return err
	}

	for i := range Gallerys {
		Gallerys[i].IsDeleted = true
		Gallerys[i].IsActive = false
		services.Update[models.Gallery](Gallerys[i], Gallerys[i], tx)
	}

	return nil
}

func ActiveInactiveGalleryByContent(id uint, typeParam string, status string, tx *gorm.DB) error {
	var Gallerys []models.Gallery
	if err := tx.Where("Galleryable_id = ? AND Galleryable_type = ?", id, typeParam).Find(&Gallerys).Error; err != nil {
		return err
	}

	for i := range Gallerys {

		if status == "active" {
			Gallerys[i].IsActive = true
		} else if status == "inactive" {
			Gallerys[i].IsActive = false
		}

		services.Update[models.Gallery](Gallerys[i], Gallerys[i], tx)
	}

	return nil
}
