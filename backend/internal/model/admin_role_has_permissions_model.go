package model

import (
	"backend/internal/dao"

	"gorm.io/gorm"
)

type AdminRoleHasPermissionsModel struct {
	db *gorm.DB
}

func NewAdminRoleHasPermissionsModel(db *gorm.DB) *AdminRoleHasPermissionsModel {
	return &AdminRoleHasPermissionsModel{db: db}
}

func (receiver AdminRoleHasPermissionsModel) PermissionIDsByRole(roleID int32) ([]int32, error) {
	items := make([]dao.AdminRoleHasPermission, 0)
	if err := receiver.db.Model(&dao.AdminRoleHasPermission{}).Select("permission_id").Where("role_id = ?", roleID).Find(&items).Error; err != nil {
		return nil, err
	}
	out := make([]int32, 0, len(items))
	for _, it := range items {
		out = append(out, it.PermissionID)
	}
	return out, nil
}

func (receiver AdminRoleHasPermissionsModel) Replace(tx *gorm.DB, roleID int32, permissionIDs []int32) error {
	if tx == nil {
		tx = receiver.db
	}
	if err := tx.Where("role_id = ?", roleID).Delete(&dao.AdminRoleHasPermission{}).Error; err != nil {
		return err
	}
	if len(permissionIDs) == 0 {
		return nil
	}
	items := make([]dao.AdminRoleHasPermission, 0, len(permissionIDs))
	for _, pid := range permissionIDs {
		items = append(items, dao.AdminRoleHasPermission{RoleID: roleID, PermissionID: pid})
	}
	return tx.Create(&items).Error
}

func (receiver AdminRoleHasPermissionsModel) DeleteByRoleID(tx *gorm.DB, roleID int32) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.Where("role_id = ?", roleID).Delete(&dao.AdminRoleHasPermission{}).Error
}
