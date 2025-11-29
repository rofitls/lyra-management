package models

import "go-lyra-management/common"

type Product struct {
	common.BaseModel
	Name          string `json:"name"`
	BrandID       *uint  `json:"brand_id"`
	CategoryID    *uint  `json:"category_id"`
	DescriptionID string `json:"description_id"`
	DescriptionEN string `json:"description_en"`
	ShopeeURL     string `json:"shopee_url"`
	TokopediaURL  string `json:"tokopedia_url"`

	IsActive  bool `gorm:"type:bool;default:true" json:"is_active"`
	IsDeleted bool `gorm:"type:bool;default:false" json:"is_deleted"`

	Thumbnail []Gallery `json:"thumbnail" gorm:"polymorphic:Galleryable;"`
	Galleries []Gallery `json:"galleries" gorm:"polymorphic:Galleryable;"`
}
