package services

import (
	"go-lyra-management/config"
	"go-lyra-management/dto"
	"go-lyra-management/utils"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetById generic function to get a record by id
func GetById[T any](id uint, c *gin.Context, preloads ...string) (item T, err error) {
	db := config.DB
	for _, p := range preloads {
		db = db.Preload(p)
	}
	err = db.Where("is_deleted = ?", false).First(&item, id).Error
	return
}

func GetByType[T any](typeParam string, c *gin.Context, preloads ...string) (item T, err error) {
	db := config.DB
	for _, p := range preloads {
		db = db.Preload(p)
	}
	err = db.Where("type = ? AND is_deleted = ?", typeParam, false).First(&item).Error
	return
}

func GetBySlug[T any](slug string, c *gin.Context, preloads ...string) (item T, err error) {
	db := config.DB
	for _, p := range preloads {
		db = db.Preload(p)
	}
	err = db.Where("slug = ? AND is_deleted = ?", slug, false).First(&item).Error
	return
}

func GetByKeyName[T any](keyName string, c *gin.Context) (item T, err error) {
	db := config.DB
	err = db.Where("key_name = ? AND is_deleted = ?", keyName, false).First(&item).Error
	return
}

func GetByKeyNamePublic[T any](keyName string, c *gin.Context) (item T, err error) {
	db := config.DB
	err = db.Where("key_name = ? AND is_deleted = ? AND is_active = ?", keyName, false, true).First(&item).Error
	return
}

// GetById generic function to get a record by id
func GetFirst[T any](c *gin.Context) (item T, err error) {
	err = config.DB.Where("is_deleted = ?", false).First(&item).Error
	return
}

func GetFirstStaticPage[T any](c *gin.Context) (item T, err error) {
	err = config.DB.First(&item).Error
	return
}

func GetList[T any](c *gin.Context, preloads ...string) (item []T, err error) {
	db := config.DB
	for _, p := range preloads {
		db = db.Preload(p)
	}
	err = db.Where("is_deleted = ?", false).Find(&item).Error
	return
}

func GetListStaticPage[T any](c *gin.Context, preloads ...string) (item []T, err error) {
	db := config.DB
	for _, p := range preloads {
		db = db.Preload(p)
	}
	err = db.Find(&item).Error
	return
}

// Save generic function to create a record
func Save[T any](input T, tx *gorm.DB) (item T, err error) {
	input = utils.NormalizeStringPointers(input)
	if err = tx.Create(&input).Error; err != nil {
		return item, err
	}
	return input, nil
}

// Update generic function to update a record
func Update[T any](input T, existing T, tx *gorm.DB) (item T, err error) {
	input = utils.NormalizeStringPointers(input)
	err = utils.ApplyNonNilFields(&existing, input)
	if err != nil {
		return item, err
	}
	if err = tx.Omit("created_by", "created_at").Save(&existing).Error; err != nil {
		return item, err
	}

	return existing, nil
}

// Delete generic function to delete a record by id
func Delete[T any](id uint, tx *gorm.DB) error {
	return tx.Where("id = ?", id).Delete(new(T)).Error
}

func DeleteWhere[T any](tx *gorm.DB, query string, args ...interface{}) error {
	return tx.Where(query, args...).Delete(new(T)).Error
}

func GetWhereFind[T any](query string, args ...interface{}) (item []T, err error) {
	db := config.DB

	baseQuery := query
	orderQuery := ""
	upperQuery := strings.ToUpper(query)
	if idx := strings.Index(upperQuery, "ORDER BY"); idx != -1 {
		baseQuery = query[:idx] // potong sebelum ORDER BY
		orderQuery = strings.TrimSpace(query[idx+len("ORDER BY"):])
	}

	err = db.Where(baseQuery, args...).
		Order(orderQuery).
		Find(&item).Error
	return
}

func GetWhereFirst[T any](query string, args ...interface{}) (item T, err error) {
	db := config.DB
	err = db.Where(query, args...).First(&item).Error
	return
}

func GetWhereDistinct[T any](columns string, query string, args ...interface{}) (items []T, err error) {
	db := config.DB

	tx := db.Distinct(columns)
	if query != "" {
		tx = tx.Where(query, args...)
	}

	err = tx.Find(&items).Error
	return
}

func Paginate[T any](c *gin.Context, db *gorm.DB, input dto.PaginationRequest, orderBy ...string) ([]T, int64, error) {
	// Normalisasi nilai default
	if input.Page <= 0 {
		input.Page = 1
	}
	if input.Limit <= 0 {
		input.Limit = 10
	}
	offset := (input.Page - 1) * input.Limit

	var result []T
	var total int64

	// Hitung total
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	order := "created_at desc"
	if len(orderBy) > 0 && orderBy[0] != "" {
		order = orderBy[0]
	}

	// Fetch data dengan pagination
	if err := db.
		Limit(input.Limit).
		Offset(offset).
		Order(order).
		Find(&result).Error; err != nil {
		return nil, 0, err
	}

	return result, total, nil
}

func PaginateWhere[T any](c *gin.Context, db *gorm.DB, input dto.PaginationRequest, query string, args ...interface{}) ([]T, int64, error) {
	// Normalisasi nilai default
	if input.Page <= 0 {
		input.Page = 1
	}
	if input.Limit <= 0 {
		input.Limit = 10
	}
	offset := (input.Page - 1) * input.Limit

	var result []T
	var total int64

	countQuery := query
	orderQuery := ""
	upperQuery := strings.ToUpper(query)
	if idx := strings.Index(upperQuery, "ORDER BY"); idx != -1 {
		countQuery = query[:idx] // potong sebelum ORDER BY
		orderQuery = strings.TrimSpace(query[idx+len("ORDER BY"):])
	}

	if err := db.
		Session(&gorm.Session{}).
		Where(countQuery, args...).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Fetch data (pakai query penuh, ada ORDER BY)
	if err := db.
		Session(&gorm.Session{}).
		Where(countQuery, args...).
		Limit(input.Limit).
		Offset(offset).
		Order(orderQuery).
		Find(&result).Error; err != nil {
		return nil, 0, err
	}

	return result, total, nil
}
