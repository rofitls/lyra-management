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

func CreateCategory(c *gin.Context) {
	input, errBind := utils.BindJSON[models.Category](c)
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
		savedInput, err := services.Save[models.Category](input, tx)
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

	var created models.Category
	created, err = services.GetById[models.Category](input.ID, c)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Record not found", err.Error())
		return
	}

	utils.Success(c, constant.CategoryConst+constant.SuccessSaved, created)
}

func UpdateCategory(c *gin.Context) {
	input, errBind := utils.BindJSON[models.Category](c)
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
		existing, err := services.GetById[models.Category](input.ID, c)
		if err != nil {
			return err
		}
		input.IsActive = existing.IsActive
		_, err = services.Update[models.Category](input, existing, tx)
		if err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Transaction failed", utils.ParseDBError(err))
		return
	}

	var updated models.Category
	updated, err = services.GetById[models.Category](input.ID, c)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Record not found", err.Error())
		return
	}

	utils.Success(c, constant.CategoryConst+constant.SuccessSaved, updated)
}

func GetCategoryById(c *gin.Context) {
	id := c.Param("id")
	item, err := services.GetById[models.Category](utils.ParseUintParam(id), c)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Record not found", err.Error())
		return
	}
	utils.Success(c, constant.CategoryConst+constant.SuccessFetch, item)
}

func GetCategoryByPage(c *gin.Context) {
	input, err := utils.BindJSON[dto.PaginationRequest](c)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid input", err.Error())
		return
	}

	db := config.DB.Model(&models.Category{})
	if input.Search != nil && *input.Search != "" {
		searchQuery := "%" + *input.Search + "%"
		db = db.Where("name_id ILIKE ? OR name_en ILIKE ?", searchQuery, searchQuery)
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

	items, total, err := services.PaginateWhere[models.Category](c, db, input, "is_deleted = ?", false)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "", err.Error())
		return
	}

	utils.Success(c, constant.CategoryConst+constant.SuccessFetch, utils.PaginationResponse(items, total, input.Page, input.Limit))

}

func SoftDeleteCategory(c *gin.Context) {
	id := c.Param("id")
	userID, ok := c.Get("user_id")
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "User ID not found", nil)
		return
	}
	ctx := context.WithValue(c.Request.Context(), utils.UserIDKey, userID)

	db := config.DB
	err := services.WithTransaction(db.WithContext(ctx), func(tx *gorm.DB) error {
		var existing models.Category
		existing, err := services.GetById[models.Category](utils.ParseUintParam(id), c)
		if err != nil {
			return err
		}

		existing.IsDeleted = true
		existing.IsActive = false

		products, err := services.GetWhereFind[models.Product]("Category_id = ?", existing.ID)

		for i := range products {
			products[i].IsActive = false
			products[i].CategoryID = nil

			_, err = services.Update[models.Product](products[i], products[i], tx)
			if err != nil {
				return err
			}

		}

		_, err = services.Update[models.Category](existing, existing, tx)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Transaction failed", utils.ParseDBError(err))
		return
	}
	utils.Success(c, constant.CategoryConst+constant.SuccessDelete, nil)

}

func ActiveInactiveCategory(c *gin.Context) {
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
		var existing models.Category
		existing, err := services.GetById[models.Category](utils.ParseUintParam(id), c)
		if err != nil {
			return err
		}

		if status == "active" {
			existing.IsActive = true
		} else if status == "inactive" {
			existing.IsActive = false
		}

		products, err := services.GetWhereFind[models.Product]("Category_id = ?", existing.ID)

		for i := range products {
			products[i].IsActive = existing.IsActive

			_, err = services.Update[models.Product](products[i], products[i], tx)
			if err != nil {
				return err
			}

		}

		_, err = services.Update[models.Category](existing, existing, tx)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Transaction failed", utils.ParseDBError(err))
		return
	}
	utils.Success(c, constant.CategoryConst+utils.TernaryString(status == "active", func() string { return constant.SuccessActive }, func() string { return constant.SuccessInactive }), nil)

}

func GetLovCategory(c *gin.Context) {
	item, err := services.GetList[models.Category](c)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Record not found", err.Error())
		return
	}

	var lovs []dto.ResponseLov
	for i := range item {
		lovs = append(lovs, dto.ResponseLov{
			Id:    item[i].ID,
			Value: item[i].NameID,
		})
	}

	utils.Success(c, constant.CategoryConst+constant.SuccessFetch, lovs)
}
