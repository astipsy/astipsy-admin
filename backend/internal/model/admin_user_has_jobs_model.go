package model

import (
	"backend/internal/dao"

	"gorm.io/gorm"
)

type AdminUserHasJobsModel struct {
	db *gorm.DB
}

func NewAdminUserHasJobsModel(db *gorm.DB) *AdminUserHasJobsModel {
	return &AdminUserHasJobsModel{db: db}
}

func (receiver AdminUserHasJobsModel) JobIDsByUser(userID int32) ([]int32, error) {
	items := make([]dao.AdminUserHasJob, 0)
	if err := receiver.db.Model(&dao.AdminUserHasJob{}).Select("job_id").Where("user_id = ?", userID).Find(&items).Error; err != nil {
		return nil, err
	}
	out := make([]int32, 0, len(items))
	for _, it := range items {
		out = append(out, it.JobID)
	}
	return out, nil
}

func (receiver AdminUserHasJobsModel) Replace(tx *gorm.DB, userID int32, jobIDs []int32) error {
	if err := tx.Where("user_id = ?", userID).Delete(&dao.AdminUserHasJob{}).Error; err != nil {
		return err
	}
	if len(jobIDs) == 0 {
		return nil
	}
	items := make([]dao.AdminUserHasJob, 0, len(jobIDs))
	for _, jid := range jobIDs {
		items = append(items, dao.AdminUserHasJob{UserID: int32(userID), JobID: int32(jid)})
	}
	return tx.Create(&items).Error
}
