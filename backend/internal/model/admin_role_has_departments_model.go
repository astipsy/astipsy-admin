package model

import (
	"backend/internal/dao"

	"gorm.io/gorm"
)

type AdminRoleHasDepartmentsModel struct {
	db *gorm.DB
}

func NewAdminRoleHasDepartmentsModel(db *gorm.DB) *AdminRoleHasDepartmentsModel {
	return &AdminRoleHasDepartmentsModel{db: db}
}

func (receiver AdminRoleHasDepartmentsModel) DepartmentIDsByRole(roleID int32) ([]int32, error) {
	items := make([]dao.AdminRoleHasDepartment, 0)
	if err := receiver.db.Model(&dao.AdminRoleHasDepartment{}).Select("department_id").Where("role_id = ?", roleID).Find(&items).Error; err != nil {
		return nil, err
	}
	out := make([]int32, 0, len(items))
	for _, it := range items {
		out = append(out, it.DepartmentID)
	}
	return out, nil
}

func (receiver AdminRoleHasDepartmentsModel) Replace(tx *gorm.DB, roleID int32, departmentIDs []int32) error {
	if tx == nil {
		tx = receiver.db
	}
	if err := tx.Where("role_id = ?", roleID).Delete(&dao.AdminRoleHasDepartment{}).Error; err != nil {
		return err
	}
	if len(departmentIDs) == 0 {
		return nil
	}
	items := make([]dao.AdminRoleHasDepartment, 0, len(departmentIDs))
	for _, did := range departmentIDs {
		items = append(items, dao.AdminRoleHasDepartment{RoleID: roleID, DepartmentID: did})
	}
	return tx.Create(&items).Error
}

func (receiver AdminRoleHasDepartmentsModel) DeleteByRoleID(tx *gorm.DB, roleID int32) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.Where("role_id = ?", roleID).Delete(&dao.AdminRoleHasDepartment{}).Error
}
