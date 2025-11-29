package models

import "go-lyra-management/common"

type News struct {
	common.BaseModel
	TitleID            string  `json:"title_id"`
	TitleEN            string  `json:"title_en"`
	DescriptionID      string  `json:"description_id"`
	DescriptionEN      string  `json:"description_en"`
	ShortDescriptionID *string `json:"short_description_id"`
	ShortDescriptionEN *string `json:"short_description_en"`
	Hashtag            *string `json:"hashtag"`
	Slug               string  `json:"slug"`
	IsActive           bool    `gorm:"type:bool;default:true" json:"is_active"`
	IsDeleted          bool    `gorm:"type:bool;default:false" json:"is_deleted"`

	Thumbnail []Gallery `json:"thumbnail" gorm:"polymorphic:Galleryable;"`
	Galleries []Gallery `json:"galleries" gorm:"polymorphic:Galleryable;"`
}
