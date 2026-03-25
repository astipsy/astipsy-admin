package model

import (
	"backend/internal/dao"

	"gorm.io/gorm"
)

type AdminRolesModel struct {
	db *gorm.DB
}

func NewAdminRolesModel(db *gorm.DB) *AdminRolesModel {
	return &AdminRolesModel{db: db}
}

func (receiver AdminRolesModel) GetAdminList(id int32, roleName string) ([]dao.AdminRole, error) {
	var list []dao.AdminRole
	db := receiver.db.Model(&dao.AdminRole{}).Where("deleted_at IS NULL").Order("id DESC")

	if roleName != "" {
		db = db.Where("role_name LIKE ?", "%"+roleName+"%")
	}

	if id > 0 {
		db = db.Where("id <> ?", id)
	}

	err := db.Order("id").Find(&list).Error
	return list, err
}

func (receiver AdminRolesModel) GetByID(id int32) (dao.AdminRole, error) {
	var item dao.AdminRole
	err := receiver.db.Model(&dao.AdminRole{}).Where("deleted_at IS NULL").Where("id = ?", id).First(&item).Error
	return item, err
}

func (receiver AdminRolesModel) Create(tx *gorm.DB, item *dao.AdminRole) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.Create(item).Error
}

func (receiver AdminRolesModel) Save(tx *gorm.DB, item *dao.AdminRole) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.Save(item).Error
}

func (receiver AdminRolesModel) DeleteByID(tx *gorm.DB, id int32) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.
		Model(&dao.AdminRole{}).
		Where("deleted_at IS NULL").
		Where("id = ?", id).
		Update("deleted_at", gorm.Expr("NOW()")).
		Error
}

func (receiver AdminRolesModel) ToggleDeletedByID(id int32) error {
	return receiver.db.
		Unscoped().
		Model(&dao.AdminRole{}).
		Where("id = ?", id).
		Update("deleted_at", gorm.Expr("IF(deleted_at IS NULL, NOW(), NULL)")).
		Error
}
