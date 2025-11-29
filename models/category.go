package models

import "go-lyra-management/common"

type Category struct {
	common.BaseModel
	NameID    string `json:"name_id"`
	NameEN    string `json:"name_en"`
	IsActive  bool   `gorm:"type:bool;default:true" json:"is_active"`
	IsDeleted bool   `gorm:"type:bool;default:false" json:"is_deleted"`
}
