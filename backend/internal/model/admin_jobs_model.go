package model

import (
	"backend/internal/dao"

	"gorm.io/gorm"
)

type AdminJobsModel struct {
	db *gorm.DB
}

func NewAdminJobsModel(db *gorm.DB) *AdminJobsModel {
	return &AdminJobsModel{db: db}
}

func (receiver AdminJobsModel) GetAdminList(current, pageSize int) (PageResult[dao.AdminJob], error) {
	db := receiver.db.Model(&dao.AdminJob{}).Where("deleted_at IS NULL").Order("id DESC")
	return Paginate[dao.AdminJob](db, current, pageSize)
}

func (receiver AdminJobsModel) GetAdminListWithName(current, pageSize int, jobName string) (PageResult[dao.AdminJob], error) {
	db := receiver.db.Model(&dao.AdminJob{}).Where("deleted_at IS NULL").Order("status ASC").Order("id DESC")
	if jobName != "" {
		db = db.Where("job_name LIKE ?", "%"+jobName+"%")
	}
	return Paginate[dao.AdminJob](db, current, pageSize)
}

func (receiver AdminJobsModel) GetByID(id int32) (dao.AdminJob, error) {
	var item dao.AdminJob
	err := receiver.db.Model(&dao.AdminJob{}).Where("deleted_at IS NULL").Where("id = ?", id).First(&item).Error
	return item, err
}

func (receiver AdminJobsModel) Create(tx *gorm.DB, item *dao.AdminJob) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.Create(item).Error
}

func (receiver AdminJobsModel) Save(tx *gorm.DB, item *dao.AdminJob) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.Save(item).Error
}

func (receiver AdminJobsModel) DeleteByID(tx *gorm.DB, id int32) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.
		Model(&dao.AdminJob{}).
		Where("deleted_at IS NULL").
		Where("id = ?", id).
		Update("deleted_at", gorm.Expr("NOW()")).
		Error
}

func (receiver AdminJobsModel) ToggleStatusByID(id int32) error {
	return receiver.db.
		Model(&dao.AdminJob{}).
		Where("id = ?", id).
		Where("deleted_at IS NULL").
		Update("status", gorm.Expr("IF(status=1,2,1)")).
		Error
}
