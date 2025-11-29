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

func UpdateHero(c *gin.Context) {
	input, errBind := utils.BindJSON[models.Hero](c)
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

		existing, err := services.GetByKeyName[models.Hero](input.KeyName, c)
		if err != nil {
			return err
		}
		_, err = services.Update[models.Hero](input, existing, tx)
		if err != nil {
			return err
		}

		return nil

	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Transaction failed", utils.ParseDBError(err))
		return
	}

	var created models.Hero
	created, err = services.GetByKeyName[models.Hero](input.KeyName, c)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Record not found", err.Error())
		return
	}

	utils.Success(c, constant.HeroConst+" "+constant.SuccessSaved, created)

}

func GetHeroes(c *gin.Context) {
	heroes, _ := services.GetList[models.Hero](c)
	for i := range heroes {
		heroes[i].Galleries = GetGallery(heroes[i].ID, constant.HeroTypeConst)
	}

	utils.Success(c, constant.HeroConst+" "+constant.SuccessFetch, heroes)
}

func GetHeroByKeyName(c *gin.Context) {
	key := c.Param("keyName")
	hero, _ := services.GetByKeyName[models.Hero](key, c)
	hero.Galleries = GetGallery(hero.ID, constant.HeroTypeConst)

	utils.Success(c, constant.HeroConst+" "+constant.SuccessFetch, hero)
}

func GetHeroByKeyNamePublic(c *gin.Context) {
	key := c.Param("keyName")
	hero, _ := services.GetByKeyNamePublic[models.Hero](key, c)
	hero.Galleries = GetGalleryPublic(hero.ID, constant.HeroTypeConst)

	utils.Success(c, constant.HeroConst+" "+constant.SuccessFetch, hero)
}

func DeleteHeroByContent(keyName string, c *gin.Context, tx *gorm.DB) error {
	hero, err := services.GetByKeyName[models.Hero](keyName, c)
	if err != nil {
		return err
	}
	return services.Delete[models.Hero](hero.ID, tx)
}

func SoftDeleteHeroByContent(keyName string, c *gin.Context, tx *gorm.DB) error {
	hero, err := services.GetByKeyName[models.Hero](keyName, c)
	if err != nil {
		return err
	}

	hero.IsActive = false
	hero.IsDeleted = true

	_, err = services.Update[models.Hero](hero, hero, tx)

	err = SoftDeleteGalleryByContent(hero.ID, constant.HeroTypeConst, tx)
	if err != nil {
		return err
	}

	return err
}

func ActiveInactiveHeroByContent(keyName string, status string, c *gin.Context, tx *gorm.DB) error {
	hero, err := services.GetByKeyName[models.Hero](keyName, c)
	if err != nil {
		return err
	}

	if status == "active" {
		hero.IsActive = true
	} else if status == "inactive" {
		hero.IsActive = false
	}

	_, err = services.Update[models.Hero](hero, hero, tx)

	err = ActiveInactiveGalleryByContent(hero.ID, constant.HeroTypeConst, status, tx)
	if err != nil {
		return err
	}
	return err
}
