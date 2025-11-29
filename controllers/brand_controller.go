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

func CreateBrand(c *gin.Context) {
	input, errBind := utils.BindJSON[models.Brand](c)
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
		input.Slug = utils.GenerateSlug(input.Name)
		savedInput, err := services.Save[models.Brand](input, tx)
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

	var created models.Brand
	created, err = services.GetById[models.Brand](input.ID, c)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Record not found", err.Error())
		return
	}

	utils.Success(c, constant.BrandConst+constant.SuccessSaved, created)
}

func UpdateBrand(c *gin.Context) {
	input, errBind := utils.BindJSON[models.Brand](c)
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
		existing, err := services.GetById[models.Brand](input.ID, c)
		if err != nil {
			return err
		}
		input.IsActive = existing.IsActive
		input.Slug = utils.GenerateSlug(input.Name)
		_, err = services.Update[models.Brand](input, existing, tx)
		if err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Transaction failed", utils.ParseDBError(err))
		return
	}

	var updated models.Brand
	updated, err = services.GetById[models.Brand](input.ID, c)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Record not found", err.Error())
		return
	}

	utils.Success(c, constant.BrandConst+constant.SuccessSaved, updated)
}

func GetBrandById(c *gin.Context) {
	id := c.Param("id")
	item, err := services.GetById[models.Brand](utils.ParseUintParam(id), c)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Record not found", err.Error())
		return
	}
	item.Galleries = GetGallery(item.ID, constant.BrandTypeConst)
	item.Logo = GetLogo(item.ID, constant.BrandTypeConst)
	utils.Success(c, constant.BrandConst+constant.SuccessFetch, item)
}

func GetBrandByPage(c *gin.Context) {
	input, err := utils.BindJSON[dto.PaginationRequest](c)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid input", err.Error())
		return
	}

	db := config.DB.Model(&models.Brand{})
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

	items, total, err := services.PaginateWhere[models.Brand](c, db, input, "is_deleted = ?", false)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "", err.Error())
		return
	}

	for i := range items {
		items[i].Logo = GetLogo(items[i].ID, constant.BrandTypeConst)
	}

	utils.Success(c, constant.BrandConst+constant.SuccessFetch, utils.PaginationResponse(items, total, input.Page, input.Limit))

}

func SoftDeleteBrand(c *gin.Context) {
	id := c.Param("id")
	userID, ok := c.Get("user_id")
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "User ID not found", nil)
		return
	}
	ctx := context.WithValue(c.Request.Context(), utils.UserIDKey, userID)

	db := config.DB
	err := services.WithTransaction(db.WithContext(ctx), func(tx *gorm.DB) error {
		var existing models.Brand
		existing, err := services.GetById[models.Brand](utils.ParseUintParam(id), c)
		if err != nil {
			return err
		}

		existing.IsDeleted = true
		existing.IsActive = false

		products, err := services.GetWhereFind[models.Product]("brand_id = ?", existing.ID)

		for i := range products {
			products[i].IsActive = false
			products[i].BrandID = nil

			_, err = services.Update[models.Product](products[i], products[i], tx)
			if err != nil {
				return err
			}

		}

		err = SoftDeleteGalleryByContent(existing.ID, constant.BrandTypeConst, tx)
		if err != nil {
			return err
		}

		_, err = services.Update[models.Brand](existing, existing, tx)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Transaction failed", utils.ParseDBError(err))
		return
	}
	utils.Success(c, constant.BrandConst+constant.SuccessDelete, nil)

}

func ActiveInactiveBrand(c *gin.Context) {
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
		var existing models.Brand
		existing, err := services.GetById[models.Brand](utils.ParseUintParam(id), c)
		if err != nil {
			return err
		}

		if status == "active" {
			existing.IsActive = true
		} else if status == "inactive" {
			existing.IsActive = false
		}

		products, err := services.GetWhereFind[models.Product]("brand_id = ?", existing.ID)

		for i := range products {
			products[i].IsActive = existing.IsActive

			_, err = services.Update[models.Product](products[i], products[i], tx)
			if err != nil {
				return err
			}

		}

		_, err = services.Update[models.Brand](existing, existing, tx)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Transaction failed", utils.ParseDBError(err))
		return
	}
	utils.Success(c, constant.BrandConst+utils.TernaryString(status == "active", func() string { return constant.SuccessActive }, func() string { return constant.SuccessInactive }), nil)

}

func GetLovBrand(c *gin.Context) {
	item, err := services.GetList[models.Brand](c)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Record not found", err.Error())
		return
	}

	var lovs []dto.ResponseLov
	for i := range item {
		lovs = append(lovs, dto.ResponseLov{
			Id:    item[i].ID,
			Value: item[i].Name,
		})
	}

	utils.Success(c, constant.BrandConst+constant.SuccessFetch, lovs)
}
