package models

import "go-lyra-management/common"

type Hero struct {
	common.BaseModel
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	Description string `json:"description"`
	KeyName     string `json:"key_name" gorm:"uniqueIndex;not null"`
	IsMultiple  bool   `json:"is_multiple"`
	IsActive    bool   `gorm:"type:bool;default:true" json:"is_active"`
	IsDeleted   bool   `gorm:"type:bool;default:false" json:"is_deleted"`

	Galleries []Gallery `json:"galleries" gorm:"polymorphic:Galleryable;"`
}

type HeroPublic struct {
	Title       string          `json:"title"`
	Subtitle    string          `json:"subtitle"`
	Description string          `json:"description"`
	KeyName     string          `json:"key_name"`
	Galleries   []GalleryPublic `json:"galleries"`
}

func MapperHeroPublic(hero Hero, galleryHeroes []GalleryPublic) HeroPublic {
	return HeroPublic{
		Title:       hero.Title,
		Subtitle:    hero.Subtitle,
		Description: hero.Description,
		KeyName:     hero.KeyName,
		Galleries:   galleryHeroes,
	}
}

func (Hero) TableName() string {
	return "heroes"
}
