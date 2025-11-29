package controllers

import (
	"context"
	"go-lyra-management/config"
	"go-lyra-management/constant"
	"go-lyra-management/models"
	"go-lyra-management/services"
	"go-lyra-management/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetFooter(c *gin.Context) {
	item, err := services.GetFirstStaticPage[models.Footer](c)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Record not found", err.Error())
		return
	}
	utils.Success(c, constant.FooterConst+constant.SuccessFetch, item)
}

func UpdateFooter(c *gin.Context) {
	input, errBind := utils.BindJSON[models.Footer](c)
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

		existing, err := services.GetFirstStaticPage[models.Footer](c)
		if err != nil {
			return err
		}
		_, err = services.Update[models.Footer](input, existing, tx)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Transaction failed", utils.ParseDBError(err))
		return
	}

	var created models.Footer
	created, err = services.GetFirstStaticPage[models.Footer](c)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Record not found", err.Error())
		return
	}

	utils.Success(c, constant.FooterConst+constant.SuccessSaved, created)
}
