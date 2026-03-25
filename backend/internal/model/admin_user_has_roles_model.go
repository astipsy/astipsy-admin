package model

import (
	"backend/internal/dao"

	"gorm.io/gorm"
)

type AdminUserHasRolesModel struct {
	db *gorm.DB
}

func NewAdminUserHasRolesModel(db *gorm.DB) *AdminUserHasRolesModel {
	return &AdminUserHasRolesModel{db: db}
}

func (receiver AdminUserHasRolesModel) RoleIDsAndIdentifiesByUserID(userID int32) ([]int32, []string, error) {
	type row struct {
		RoleID   int32   `gorm:"column:role_id"`
		Identify *string `gorm:"column:identify"`
	}

	var rows []row
	err := receiver.db.
		Table(dao.TableNameAdminUserHasRole+" as ur").
		Select("ur.role_id, r.identify").
		Joins("join "+dao.TableNameAdminRole+" as r on r.id = ur.role_id and r.deleted_at is null").
		Where("ur.user_id = ?", userID).
		Find(&rows).
		Error
	if err != nil {
		return nil, nil, err
	}

	roleIDs := make([]int32, 0, len(rows))
	roleNameSet := make(map[string]struct{}, len(rows))
	roleNames := make([]string, 0, len(rows))
	for _, r := range rows {
		roleIDs = append(roleIDs, r.RoleID)
		if r.Identify == nil || *r.Identify == "" {
			continue
		}
		if _, ok := roleNameSet[*r.Identify]; ok {
			continue
		}
		roleNameSet[*r.Identify] = struct{}{}
		roleNames = append(roleNames, *r.Identify)
	}

	return roleIDs, roleNames, nil
}

func (receiver AdminUserHasRolesModel) RoleIDsByUser(userID int32) ([]int32, error) {
	items := make([]dao.AdminUserHasRole, 0)
	if err := receiver.db.Model(&dao.AdminUserHasRole{}).Select("role_id").Where("user_id = ?", userID).Find(&items).Error; err != nil {
		return nil, err
	}
	out := make([]int32, 0, len(items))
	for _, it := range items {
		out = append(out, it.RoleID)
	}
	return out, nil
}

func (receiver AdminUserHasRolesModel) Replace(tx *gorm.DB, userID int32, roleIDs []int32) error {
	if err := tx.Where("user_id = ?", userID).Delete(&dao.AdminUserHasRole{}).Error; err != nil {
		return err
	}
	if len(roleIDs) == 0 {
		return nil
	}
	items := make([]dao.AdminUserHasRole, 0, len(roleIDs))
	for _, rid := range roleIDs {
		items = append(items, dao.AdminUserHasRole{UserID: int32(userID), RoleID: int32(rid)})
	}
	return tx.Create(&items).Error
}
