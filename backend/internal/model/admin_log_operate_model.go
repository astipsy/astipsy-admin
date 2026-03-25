package model

import (
	"backend/internal/dao"
	"strings"

	"gorm.io/gorm"
)

type AdminLogOperateModel struct {
	db *gorm.DB
}

func NewAdminLogOperateModel(db *gorm.DB) *AdminLogOperateModel {
	return &AdminLogOperateModel{db: db}
}

type OperateLogList struct {
	dao.AdminLogOperate
	Creator dao.AdminUser `gorm:"foreignKey:ID;references:CreatorID"`
}

func (receiver AdminLogOperateModel) GetAdminList(current, pageSize int, scope string, creatorID int32) (PageResult[OperateLogList], error) {
	db := receiver.db.Order("id DESC").Preload("Creator")

	if strings.TrimSpace(scope) == "self" && creatorID > 0 {
		db = db.Where("creator_id = ?", creatorID)
	}

	return Paginate[OperateLogList](db, current, pageSize)
}
