package models

import "go-lyra-management/common"

type Footer struct {
	common.BaseModel
	Credits       *string `json:"credits"`
	PrivacyPolicy *string `json:"privacy_policy"`
	Contact       *string `json:"contact"`
	Email         *string `json:"email"`
	Sosmed1       *string `json:"sosmed1"`
	Sosmed2       *string `json:"sosmed2"`
	Sosmed3       *string `json:"sosmed3"`
	Sosmed4       *string `json:"sosmed4"`
	Sosmed5       *string `json:"sosmed5"`
	Group_        *string `json:"group_"`
	Governance    *string `json:"governance"`
}
