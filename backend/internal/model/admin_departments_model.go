package model

import (
	"backend/internal/dao"

	"gorm.io/gorm"
)

type AdminDepartmentsModel struct {
	db *gorm.DB
}

func NewAdminDepartmentsModel(db *gorm.DB) *AdminDepartmentsModel {
	return &AdminDepartmentsModel{db: db}
}

func (receiver AdminDepartmentsModel) GetAdminList(current, pageSize int) (PageResult[dao.AdminDepartment], error) {
	db := receiver.db.Model(&dao.AdminDepartment{}).Where("deleted_at IS NULL").Order("id DESC")
	return Paginate[dao.AdminDepartment](db, current, pageSize)
}

func (receiver AdminDepartmentsModel) ListByNameLike(name string) ([]dao.AdminDepartment, error) {
	db := receiver.db.Model(&dao.AdminDepartment{}).Where("deleted_at IS NULL").Order("sort asc, id asc")
	if name != "" {
		db = db.Where("department_name LIKE ?", "%"+name+"%")
	}
	out := make([]dao.AdminDepartment, 0)
	return out, db.Find(&out).Error
}

func (receiver AdminDepartmentsModel) GetByID(id int32) (dao.AdminDepartment, error) {
	var item dao.AdminDepartment
	err := receiver.db.Model(&dao.AdminDepartment{}).Where("deleted_at IS NULL").Where("id = ?", id).First(&item).Error
	return item, err
}

func (receiver AdminDepartmentsModel) Create(tx *gorm.DB, item *dao.AdminDepartment) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.Create(item).Error
}

func (receiver AdminDepartmentsModel) Save(tx *gorm.DB, item *dao.AdminDepartment) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.Save(item).Error
}

func (receiver AdminDepartmentsModel) DeleteByID(tx *gorm.DB, id int32) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.
		Model(&dao.AdminDepartment{}).
		Where("deleted_at IS NULL").
		Where("id = ?", id).
		Update("deleted_at", gorm.Expr("NOW()")).
		Error
}

func (receiver AdminDepartmentsModel) ToggleStatusByID(id int32) error {
	return receiver.db.
		Model(&dao.AdminDepartment{}).
		Where("id = ?", id).
		Where("deleted_at IS NULL").
		Update("status", gorm.Expr("IF(status=1,2,1)")).
		Error
}
