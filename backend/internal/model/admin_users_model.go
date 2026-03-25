package model

import (
	"backend/internal/dao"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AdminUsersModel struct {
	db *gorm.DB
}

func NewAdminUsersModel(db *gorm.DB) *AdminUsersModel {
	return &AdminUsersModel{db: db}
}

func (receiver AdminUsersModel) GetByEmail(email string) (dao.AdminUser, error) {
	var info dao.AdminUser
	err := receiver.db.Model(&dao.AdminUser{}).Where("deleted_at IS NULL").Where("email = ?", email).First(&info).Error
	return info, err
}

func (receiver AdminUsersModel) LogoutByID(id int32) error {
	return receiver.db.
		Model(&dao.AdminUser{}).
		Where("id = ?", id).
		Where("deleted_at IS NULL").
		Updates(map[string]any{"remember_token": nil, "updated_at": time.Now()}).
		Error
}

func (receiver AdminUsersModel) GetByToken(token string) (dao.AdminUser, error) {
	token = strings.TrimSpace(token)
	var info dao.AdminUser
	err := receiver.db.
		Model(&dao.AdminUser{}).
		Where("deleted_at IS NULL").
		Where("remember_token = ?", token).
		Take(&info).Error
	return info, err
}

func (receiver AdminUsersModel) GetByID(id int32) (dao.AdminUser, error) {
	var info dao.AdminUser
	err := receiver.db.
		Model(&dao.AdminUser{}).
		Where("deleted_at IS NULL").
		Where("id = ?", id).
		Take(&info).Error
	return info, err
}

func (receiver AdminUsersModel) Save(tx *gorm.DB, info dao.AdminUser) error {
	if tx == nil {
		tx = receiver.db
	}
	return receiver.db.Save(&info).Error
}

func (receiver AdminUsersModel) Create(tx *gorm.DB, info dao.AdminUser) error {
	if tx == nil {
		tx = receiver.db
	}
	return tx.Create(&info).Error
}

func (receiver AdminUsersModel) Delete(info *dao.AdminUser) error {
	if info == nil {
		return nil
	}
	return receiver.db.
		Model(&dao.AdminUser{}).
		Where("deleted_at IS NULL").
		Where("id = ?", info.ID).
		Update("deleted_at", gorm.Expr("NOW()")).
		Error
}

func (receiver AdminUsersModel) ToggleStatusByID(id int32) error {
	return receiver.db.
		Model(&dao.AdminUser{}).
		Where("deleted_at IS NULL").
		Where("id = ?", id).
		Update("status", gorm.Expr("IF(status=1,2,1)")).
		Error
}

type UserExportRow struct {
	ID        int32
	Username  string
	Email     string
	Status    int32
	CreatedAt *time.Time
}

func (receiver AdminUsersModel) ExportRows() ([]UserExportRow, error) {
	out := make([]UserExportRow, 0)
	err := receiver.db.
		Model(&dao.AdminUser{}).
		Select("id,username,email,status,created_at").
		Where("deleted_at IS NULL").
		Order("id DESC").
		Scan(&out).Error
	return out, err
}

func (receiver AdminUsersModel) GetAdminList(current, pageSize int, username, email string, status, departmentID int64) (PageResult[dao.AdminUser], error) {
	db := receiver.db.Model(&dao.AdminUser{}).Where("deleted_at IS NULL").Order("status ASC").Order("id DESC")

	if username != "" {
		db = db.Where("username LIKE ?", "%"+username+"%")
	}
	if email != "" {
		db = db.Where("email LIKE ?", "%"+email+"%")
	}
	if status > 0 {
		db = db.Where("status = ?", status)
	}
	if departmentID > 0 {
		db = db.Where("department_id = ?", departmentID)
	}
	return Paginate[dao.AdminUser](db, current, pageSize)
}
