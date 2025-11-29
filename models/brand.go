package models

import "go-lyra-management/common"

type Brand struct {
	common.BaseModel
	Name          string `json:"name"`
	DescriptionID string `json:"description_id"`
	DescriptionEN string `json:"description_en"`
	Slug          string `json:"slug"`
	IsActive      bool   `gorm:"type:bool;default:true" json:"is_active"`
	IsDeleted     bool   `gorm:"type:bool;default:false" json:"is_deleted"`

	Logo      []Gallery `json:"logo" gorm:"polymorphic:Galleryable;"`
	Galleries []Gallery `json:"galleries" gorm:"polymorphic:Galleryable;"`
}
