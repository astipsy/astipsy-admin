package model

import (
	"backend/internal/dao"

	"gorm.io/gorm"
)

type AdminModulesModel struct {
	db *gorm.DB
}

func NewAdminModulesModel(db *gorm.DB) *AdminModulesModel {
	return &AdminModulesModel{db: db}
}

func (receiver AdminModulesModel) GetAdminList(current, pageSize int, name string) (PageResult[dao.AdminModule], error) {
	db := receiver.db.Model(&dao.AdminModule{}).Where("deleted_at IS NULL")
	if name != "" {
		db = db.Where("name LIKE ?", "%"+name+"%")
	}
	return Paginate[dao.AdminModule](db, current, pageSize)
}

func (receiver AdminModulesModel) GetList() ([]dao.AdminModule, error) {
	var list []dao.AdminModule
	return list, receiver.db.Model(&dao.AdminModule{}).Where("deleted_at IS NULL").Find(&list).Error
}

func (receiver AdminModulesModel) GetByID(id int32) (*dao.AdminModule, error) {
	var module dao.AdminModule
	err := receiver.db.Model(&dao.AdminModule{}).Where("deleted_at IS NULL").Where("id = ?", id).First(&module).Error
	if err != nil {
		return nil, err
	}
	return &module, nil
}

func (receiver AdminModulesModel) GetByIdentifier(identifier string) (*dao.AdminModule, error) {
	var module dao.AdminModule
	err := receiver.db.Model(&dao.AdminModule{}).Where("deleted_at IS NULL").Where("identifier = ?", identifier).First(&module).Error
	if err != nil {
		return nil, err
	}
	return &module, nil
}

func (receiver AdminModulesModel) Create(tx *gorm.DB, item *dao.AdminModule) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.Create(item).Error
}

func (receiver AdminModulesModel) Save(tx *gorm.DB, item *dao.AdminModule) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.Save(item).Error
}

func (receiver AdminModulesModel) DeleteByID(tx *gorm.DB, id int32) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.
		Model(&dao.AdminModule{}).
		Where("deleted_at IS NULL").
		Where("id = ?", id).
		Update("deleted_at", gorm.Expr("NOW()")).
		Error
}
