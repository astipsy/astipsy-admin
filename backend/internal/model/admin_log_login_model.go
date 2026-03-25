package model

import (
	"backend/internal/dao"

	"gorm.io/gorm"
)

type AdminLogLoginModel struct {
	db *gorm.DB
}

func NewAdminLogLoginModel(db *gorm.DB) *AdminLogLoginModel {
	return &AdminLogLoginModel{db: db}
}

func (receiver AdminLogLoginModel) Save(info dao.AdminLogLogin) error {
	return receiver.db.Save(&info).Error
}

func (receiver AdminLogLoginModel) Create(info dao.AdminLogLogin) error {
	return receiver.db.Create(&info).Error
}

func (receiver AdminLogLoginModel) Delete(info *dao.AdminLogLogin) error {
	return receiver.db.Delete(info).Error
}

func (receiver AdminLogLoginModel) GetAdminList(current, pageSize int) (PageResult[dao.AdminLogLogin], error) {
	db := receiver.db.Order("id DESC")
	return Paginate[dao.AdminLogLogin](db, current, pageSize)
}
