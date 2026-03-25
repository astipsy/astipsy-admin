package model

import (
	"backend/internal/dao"

	"gorm.io/gorm"
)

type AdminPermissionsModel struct {
	db *gorm.DB
}

func NewAdminPermissionsModel(db *gorm.DB) *AdminPermissionsModel {
	return &AdminPermissionsModel{db: db}
}

func (receiver AdminPermissionsModel) ListAll() ([]dao.AdminPermission, error) {
	var info []dao.AdminPermission
	return info, receiver.db.
		Model(&dao.AdminPermission{}).
		Where("deleted_at IS NULL").
		Order("sort asc, id asc").
		Find(&info).
		Error
}

func (receiver AdminPermissionsModel) ListByRoleIDs(roleIDs []int32) ([]dao.AdminPermission, error) {
	if len(roleIDs) == 0 {
		return []dao.AdminPermission{}, nil
	}
	var info []dao.AdminPermission
	return info, receiver.db.
		Table(dao.TableNameAdminPermission+" as p").
		Select("distinct p.*").
		Joins("join "+dao.TableNameAdminRoleHasPermission+" as rp on rp.permission_id = p.id").
		Where("p.deleted_at IS NULL").
		Where("rp.role_id in ?", roleIDs).
		Order("p.sort asc, p.id asc").
		Find(&info).
		Error
}

func (receiver AdminPermissionsModel) GetAdminList(current, pageSize int) (PageResult[dao.AdminPermission], error) {
	db := receiver.db.Model(&dao.AdminPermission{}).Where("deleted_at IS NULL").Order("id DESC")
	return Paginate[dao.AdminPermission](db, current, pageSize)
}

func (receiver AdminPermissionsModel) NamesByIDs(ids []int32) (map[int32]string, error) {
	if len(ids) == 0 {
		return map[int32]string{}, nil
	}
	type row struct {
		ID             int32
		PermissionName string
	}
	rows := make([]row, 0)
	err := receiver.db.
		Model(&dao.AdminPermission{}).
		Select("id,permission_name").
		Where("deleted_at IS NULL").
		Where("id IN ?", ids).
		Scan(&rows).
		Error
	if err != nil {
		return nil, err
	}
	out := make(map[int32]string, len(rows))
	for _, r := range rows {
		out[r.ID] = r.PermissionName
	}
	return out, nil
}

func (m AdminPermissionsModel) ByIDs(ids []int32) ([]dao.AdminPermission, error) {
	if len(ids) == 0 {
		return []dao.AdminPermission{}, nil
	}
	out := make([]dao.AdminPermission, 0)
	err := m.db.
		Model(&dao.AdminPermission{}).
		Where("deleted_at IS NULL").
		Where("id IN ?", ids).
		Order("sort,id").
		Find(&out).
		Error
	return out, err
}

func (receiver AdminPermissionsModel) ListForTree(permissionName, from string) ([]dao.AdminPermission, error) {
	db := receiver.db.Model(&dao.AdminPermission{}).Where("deleted_at IS NULL").Order("sort asc, id asc")
	if permissionName != "" {
		db = db.Where("permission_name LIKE ?", "%"+permissionName+"%")
	}
	_ = from
	out := make([]dao.AdminPermission, 0)
	return out, db.Find(&out).Error
}

func (receiver AdminPermissionsModel) GetByID(id int32) (dao.AdminPermission, error) {
	var item dao.AdminPermission
	err := receiver.db.
		Model(&dao.AdminPermission{}).
		Where("deleted_at IS NULL").
		Where("id = ?", id).
		First(&item).
		Error
	return item, err
}

func (receiver AdminPermissionsModel) Create(tx *gorm.DB, item *dao.AdminPermission) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.Create(item).Error
}

func (receiver AdminPermissionsModel) Save(tx *gorm.DB, item *dao.AdminPermission) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.Save(item).Error
}

func (receiver AdminPermissionsModel) DeleteByID(tx *gorm.DB, id int32) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.
		Model(&dao.AdminPermission{}).
		Where("deleted_at IS NULL").
		Where("id = ?", id).
		Update("deleted_at", gorm.Expr("NOW()")).
		Error
}

func (receiver AdminPermissionsModel) ToggleHiddenByID(id int32) error {
	return receiver.db.
		Model(&dao.AdminPermission{}).
		Where("id = ?", id).
		Where("deleted_at IS NULL").
		Update("hidden", gorm.Expr("IF(hidden=1,2,1)")).
		Error
}

func (receiver AdminPermissionsModel) DistinctModules() ([]string, error) {
	out := make([]string, 0)
	err := receiver.db.
		Model(&dao.AdminPermission{}).
		Distinct().
		Where("deleted_at IS NULL").
		Where("module <> ''").
		Order("module asc").
		Pluck("module", &out).
		Error
	return out, err
}

func (receiver AdminPermissionsModel) DistinctMarksByModule(module string) ([]string, error) {
	out := make([]string, 0)
	db := receiver.db.Model(&dao.AdminPermission{}).Distinct().Where("deleted_at IS NULL")
	if module != "" {
		db = db.Where("module = ?", module)
	}
	err := db.
		Where("permission_mark <> ''").
		Order("permission_mark asc").
		Pluck("permission_mark", &out).
		Error
	return out, err
}

func (receiver AdminPermissionsModel) DistinctComponentsByModule(module string) ([]string, error) {
	out := make([]string, 0)
	db := receiver.db.Model(&dao.AdminPermission{}).Distinct().Where("deleted_at IS NULL")
	if module != "" {
		db = db.Where("module = ?", module)
	}
	err := db.
		Where("component <> ''").
		Order("component asc").
		Pluck("component", &out).
		Error
	return out, err
}
