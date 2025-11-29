package controllers

import (
	"context"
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

func CreateNews(c *gin.Context) {
	input, errBind := utils.BindJSON[models.News](c)
	if errBind != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid input", errBind.Error())
		return
	}

	userID, ok := c.Get("user_id")
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "User ID not found", nil)
		return
	}
	ctx := context.WithValue(c.Request.Context(), utils.UserIDKey, userID)

	db := config.DB
	err := services.WithTransaction(db.WithContext(ctx), func(tx *gorm.DB) error {
		input.IsActive = true
		input.Slug = utils.GenerateSlug(input.TitleID)
		savedInput, err := services.Save[models.News](input, tx)
		if err != nil {
			return err
		}
		input = savedInput

		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Transaction failed", utils.ParseDBError(err))
		return
	}

	var created models.News
	created, err = services.GetById[models.News](input.ID, c)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Record not found", err.Error())
		return
	}

	utils.Success(c, constant.NewsConst+constant.SuccessSaved, created)
}

func UpdateNews(c *gin.Context) {
	input, errBind := utils.BindJSON[models.News](c)
	if errBind != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid input", errBind.Error())
		return
	}

	userID, ok := c.Get("user_id")
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "User ID not found", nil)
		return
	}
	ctx := context.WithValue(c.Request.Context(), utils.UserIDKey, userID)

	db := config.DB
	err := services.WithTransaction(db.WithContext(ctx), func(tx *gorm.DB) error {
		input.Slug = utils.GenerateSlug(input.TitleID)
		existing, err := services.GetById[models.News](input.ID, c)
		if err != nil {
			return err
		}
		input.IsActive = existing.IsActive
		_, err = services.Update[models.News](input, existing, tx)
		if err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Transaction failed", utils.ParseDBError(err))
		return
	}

	var updated models.News
	updated, err = services.GetById[models.News](input.ID, c)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Record not found", err.Error())
		return
	}

	utils.Success(c, constant.NewsConst+constant.SuccessSaved, updated)
}

func GetNewsById(c *gin.Context) {
	id := c.Param("id")
	item, err := services.GetById[models.News](utils.ParseUintParam(id), c)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Record not found", err.Error())
		return
	}
	item.Thumbnail = GetThumbnail(item.ID, constant.NewsTypeConst)
	item.Galleries = GetGallery(item.ID, constant.NewsTypeConst)
	utils.Success(c, constant.NewsConst+constant.SuccessFetch, item)
}

func GetNewsByPage(c *gin.Context) {
	input, err := utils.BindJSON[dto.PaginationRequest](c)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid input", err.Error())
		return
	}

	db := config.DB.Model(&models.News{})
	if input.Search != nil && *input.Search != "" {
		searchQuery := "%" + *input.Search + "%"
		db = db.Where("title_id ILIKE ? OR title_en ILIKE ? OR description_id ILIKE ? OR description_en ILIKE ?", searchQuery, searchQuery, searchQuery, searchQuery)
	}

	if input.Status != nil && *input.Status != "" {
		var status bool
		if *input.Status == constant.ActiveConst {
			status = true
		} else if *input.Status == constant.InactiveConst {
			status = false
		}
		db = db.Where("is_active = ?", status)
	}

	items, total, err := services.PaginateWhere[models.News](c, db, input, "is_deleted = ?", false)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "", err.Error())
		return
	}

	for i := range items {
		items[i].Thumbnail = GetThumbnail(items[i].ID, constant.NewsTypeConst)
	}

	utils.Success(c, constant.NewsConst+" "+constant.SuccessFetch, utils.PaginationResponse(items, total, input.Page, input.Limit))

}

func SoftDeleteNews(c *gin.Context) {
	id := c.Param("id")
	userID, ok := c.Get("user_id")
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "User ID not found", nil)
		return
	}
	ctx := context.WithValue(c.Request.Context(), utils.UserIDKey, userID)

	db := config.DB
	err := services.WithTransaction(db.WithContext(ctx), func(tx *gorm.DB) error {
		var existing models.News
		existing, err := services.GetById[models.News](utils.ParseUintParam(id), c)
		if err != nil {
			return err
		}

		existing.IsDeleted = true
		existing.IsActive = false
		_, err = services.Update[models.News](existing, existing, tx)
		if err != nil {
			return err
		}

		err = SoftDeleteGalleryByContent(existing.ID, constant.NewsTypeConst, tx)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Transaction failed", utils.ParseDBError(err))
		return
	}
	utils.Success(c, constant.NewsConst+" "+constant.SuccessDelete, nil)

}

func ActiveInactiveNews(c *gin.Context) {
	id := c.Param("id")
	status := c.Param("status")
	userID, ok := c.Get("user_id")
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "User ID not found", nil)
		return
	}
	ctx := context.WithValue(c.Request.Context(), utils.UserIDKey, userID)

	db := config.DB
	err := services.WithTransaction(db.WithContext(ctx), func(tx *gorm.DB) error {
		var existing models.News
		existing, err := services.GetById[models.News](utils.ParseUintParam(id), c)
		if err != nil {
			return err
		}

		if status == "active" {
			existing.IsActive = true
		} else if status == "inactive" {
			existing.IsActive = false
		}

		_, err = services.Update[models.News](existing, existing, tx)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Transaction failed", utils.ParseDBError(err))
		return
	}
	utils.Success(c, constant.NewsConst+" "+utils.TernaryString(status == "active", func() string { return constant.SuccessActive }, func() string { return constant.SuccessInactive }), nil)

}
