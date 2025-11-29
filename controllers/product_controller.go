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

func CreateProduct(c *gin.Context) {
	input, errBind := utils.BindJSON[models.Product](c)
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
		_, err := services.GetById[models.Brand](*utils.UintPtr(*input.BrandID), c)
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf(constant.BrandConst + constant.ErrorNotFound)
		}

		_, err = services.GetById[models.Category](*utils.UintPtr(*input.CategoryID), c)
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf(constant.CategoryConst + constant.ErrorNotFound)
		}

		input.IsActive = true
		savedInput, err := services.Save[models.Product](input, tx)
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

	var created models.Product
	created, err = services.GetById[models.Product](input.ID, c)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Record not found", err.Error())
		return
	}

	utils.Success(c, constant.ProductConst+constant.SuccessSaved, created)
}

func UpdateProduct(c *gin.Context) {
	input, errBind := utils.BindJSON[models.Product](c)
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
		_, err := services.GetById[models.Brand](*utils.UintPtr(*input.BrandID), c)
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf(constant.BrandConst + constant.ErrorNotFound)
		}

		_, err = services.GetById[models.Category](*utils.UintPtr(*input.CategoryID), c)
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf(constant.CategoryConst + constant.ErrorNotFound)
		}

		existing, err := services.GetById[models.Product](input.ID, c)
		if err != nil {
			return err
		}
		input.IsActive = existing.IsActive
		_, err = services.Update[models.Product](input, existing, tx)
		if err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Transaction failed", utils.ParseDBError(err))
		return
	}

	var updated models.Product
	updated, err = services.GetById[models.Product](input.ID, c)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Record not found", err.Error())
		return
	}

	utils.Success(c, constant.ProductConst+constant.SuccessSaved, updated)
}

func GetProductById(c *gin.Context) {
	id := c.Param("id")
	item, err := services.GetById[models.Product](utils.ParseUintParam(id), c)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Record not found", err.Error())
		return
	}
	item.Thumbnail = GetThumbnail(item.ID, constant.ProductTypeConst)
	item.Galleries = GetGallery(item.ID, constant.ProductTypeConst)
	utils.Success(c, constant.ProductConst+constant.SuccessFetch, item)
}

func GetProductByPage(c *gin.Context) {
	input, err := utils.BindJSON[dto.PaginationRequest](c)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid input", err.Error())
		return
	}

	db := config.DB.Model(&models.Product{})
	if input.Search != nil && *input.Search != "" {
		searchQuery := "%" + *input.Search + "%"
		db = db.Where("name ILIKE ?", searchQuery)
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

	items, total, err := services.PaginateWhere[models.Product](c, db, input, "is_deleted = ?", false)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "", err.Error())
		return
	}

	for i := range items {
		items[i].Thumbnail = GetThumbnail(items[i].ID, constant.ProductTypeConst)
	}

	utils.Success(c, constant.ProductConst+constant.SuccessFetch, utils.PaginationResponse(items, total, input.Page, input.Limit))

}

func SoftDeleteProduct(c *gin.Context) {
	id := c.Param("id")
	userID, ok := c.Get("user_id")
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "User ID not found", nil)
		return
	}
	ctx := context.WithValue(c.Request.Context(), utils.UserIDKey, userID)

	db := config.DB
	err := services.WithTransaction(db.WithContext(ctx), func(tx *gorm.DB) error {
		var existing models.Product
		existing, err := services.GetById[models.Product](utils.ParseUintParam(id), c)
		if err != nil {
			return err
		}

		existing.IsDeleted = true
		existing.IsActive = false
		_, err = services.Update[models.Product](existing, existing, tx)
		if err != nil {
			return err
		}

		err = SoftDeleteGalleryByContent(existing.ID, constant.ProductTypeConst, tx)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Transaction failed", utils.ParseDBError(err))
		return
	}
	utils.Success(c, constant.ProductConst+constant.SuccessDelete, nil)

}

func ActiveInactiveProduct(c *gin.Context) {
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
		var existing models.Product
		existing, err := services.GetById[models.Product](utils.ParseUintParam(id), c)
		if err != nil {
			return err
		}

		if status == "active" {
			existing.IsActive = true
		} else if status == "inactive" {
			existing.IsActive = false
		}

		_, err = services.Update[models.Product](existing, existing, tx)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Transaction failed", utils.ParseDBError(err))
		return
	}
	utils.Success(c, constant.ProductConst+utils.TernaryString(status == "active", func() string { return constant.SuccessActive }, func() string { return constant.SuccessInactive }), nil)

}
