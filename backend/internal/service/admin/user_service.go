package admin

import (
	"backend/internal/dao"
	"backend/internal/model"
	"backend/internal/tools"
	"backend/internal/types"
	"errors"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type UserService struct {
	db                *gorm.DB
	usersModel        *model.AdminUsersModel
	userHasRolesModel *model.AdminUserHasRolesModel
	userHasJobsModel  *model.AdminUserHasJobsModel
	logLoginModel     *model.AdminLogLoginModel
	logOperateModel   *model.AdminLogOperateModel
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{
		db:                db,
		usersModel:        model.NewAdminUsersModel(db),
		userHasRolesModel: model.NewAdminUserHasRolesModel(db),
		userHasJobsModel:  model.NewAdminUserHasJobsModel(db),
		logLoginModel:     model.NewAdminLogLoginModel(db),
		logOperateModel:   model.NewAdminLogOperateModel(db),
	}
}

func (receiver UserService) ListUsers(req types.UserListRequest) ([]types.UserListResponse, int64, error) {
	userList, err := receiver.usersModel.GetAdminList(req.Page, req.Limit, req.Username, req.Email, req.Status, req.DepartmentID)
	if err != nil {
		return []types.UserListResponse{}, 0, err
	}

	var result []types.UserListResponse
	for _, u := range userList.List {
		avatar := ""
		if u.Avatar != nil {
			avatar = *u.Avatar
		}
		result = append(result, types.UserListResponse{
			ID:           u.ID,
			Username:     u.Username,
			Avatar:       avatar,
			Email:        u.Email,
			Status:       u.Status,
			DepartmentID: u.DepartmentID,
			CreatedAt:    u.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return result, userList.Total, nil
}

func (receiver UserService) ShowUser(id int32) (*types.UserShowResponse, error) {
	u, err := receiver.usersModel.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("账户不存在")
		}
	}

	roleIDs, _ := receiver.userHasRolesModel.RoleIDsByUser(id)
	jobIDs, _ := receiver.userHasJobsModel.JobIDsByUser(id)
	avatar := ""
	if u.Avatar != nil {
		avatar = *u.Avatar
	}
	return &types.UserShowResponse{
		ID:           u.ID,
		Username:     u.Username,
		Avatar:       avatar,
		Email:        u.Email,
		Roles:        roleIDs,
		DepartmentID: u.DepartmentID,
		Jobs:         jobIDs,
		Status:       u.Status,
		CreatedAt:    u.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (receiver UserService) CreateUser(req types.UserUpdateRequest) (int32, error) {
	password, err := tools.HashPassword(req.Password)
	if err != nil {
		return 0, errors.New("系统错误")
	}

	var newID int32
	err = receiver.db.Transaction(func(tx *gorm.DB) error {
		u := dao.AdminUser{
			Username:     req.Username,
			Password:     password,
			Email:        req.Email,
			DepartmentID: req.DepartmentID,
			CreatorID:    0,
			Status:       req.Status,
		}
		if req.Avatar != "" {
			u.Avatar = &req.Avatar
		}
		if err := receiver.usersModel.Create(tx, u); err != nil {
			return err
		}
		newID = u.ID
		if len(req.Roles) > 0 {
			if err := receiver.userHasRolesModel.Replace(tx, newID, req.Roles); err != nil {
				return err
			}
		}
		if len(req.Jobs) > 0 {
			if err := receiver.userHasJobsModel.Replace(tx, newID, req.Jobs); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil || newID <= 0 {
		return 0, nil
	}
	return newID, nil
}

func (receiver UserService) UpdateUser(id int32, req types.UserUpdateRequest) error {
	password, err := tools.HashPassword(req.Password)
	if err != nil {
		return errors.New("系统错误")
	}

	userInfo, err := receiver.usersModel.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("账户不存在")
		}
		return errors.New("系统错误")
	}

	userInfo.Username = req.Username
	userInfo.Password = password
	userInfo.Email = req.Email
	userInfo.DepartmentID = req.DepartmentID
	userInfo.Status = req.Status
	if req.Avatar != "" {
		userInfo.Avatar = &req.Avatar
	}

	err = receiver.db.Transaction(func(tx *gorm.DB) error {
		_ = receiver.usersModel.Save(tx, userInfo)
		if len(req.Roles) > 0 {
			if err := receiver.userHasRolesModel.Replace(tx, id, req.Roles); err != nil {
				return err
			}
		}
		if len(req.Jobs) > 0 {
			if err := receiver.userHasJobsModel.Replace(tx, id, req.Jobs); err != nil {
				return err
			}
		}
		return nil
	})

	return err
}

func (receiver UserService) DeleteUser(id int32) error {
	userInfo, err := receiver.usersModel.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("账户不存在")
		}
		return errors.New("系统错误")
	}
	err = receiver.usersModel.Delete(&userInfo)
	if err != nil {
		return errors.New("系统错误")
	}
	return nil
}

func (receiver UserService) ToggleUser(id int32) error {
	err := receiver.usersModel.ToggleStatusByID(id)
	if err != nil {
		return errors.New("系统错误")
	}
	return nil
}

func (receiver UserService) ExportUsersExcel() ([]byte, string, error) {
	rows, err := receiver.usersModel.ExportRows()
	filename := "users-" + strconv.FormatInt(time.Now().Unix(), 10) + ".xls"
	if err != nil {
		return nil, filename, errors.New("系统错误")
	}
	b := &strings.Builder{}
	b.WriteString("\ufeff")
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	b.WriteString(`<Workbook xmlns="urn:schemas-microsoft-com:office:spreadsheet" xmlns:o="urn:schemas-microsoft-com:office:office" xmlns:x="urn:schemas-microsoft-com:office:excel" xmlns:ss="urn:schemas-microsoft-com:office:spreadsheet" xmlns:html="http://www.w3.org/TR/REC-html40">`)
	b.WriteString(`<Worksheet ss:Name="Users"><Table>`)

	writeRow := func(cells [][2]string) {
		b.WriteString("<Row>")
		for _, c := range cells {
			b.WriteString(`<Cell><Data ss:Type="`)
			b.WriteString(c[0])
			b.WriteString(`">`)
			b.WriteString(xmlEscapeString(c[1]))
			b.WriteString(`</Data></Cell>`)
		}
		b.WriteString("</Row>")
	}

	writeRow([][2]string{
		{"String", "ID"},
		{"String", "用户名"},
		{"String", "邮箱"},
		{"String", "状态"},
		{"String", "注册时间"},
	})
	for _, r := range rows {
		status := "禁用"
		if r.Status == 1 {
			status = "启用"
		}
		createdAt := ""
		if r.CreatedAt != nil {
			createdAt = r.CreatedAt.Format("2006-01-02 15:04:05")
		}
		writeRow([][2]string{
			{"Number", strconv.FormatInt(int64(r.ID), 10)},
			{"String", r.Username},
			{"String", r.Email},
			{"String", status},
			{"String", createdAt},
		})
	}

	b.WriteString(`</Table></Worksheet></Workbook>`)
	return []byte(b.String()), filename, nil
}

func xmlEscapeString(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&apos;",
	)
	return r.Replace(s)
}

func (receiver UserService) ListLoginLogs(req types.LoginLogRequest) ([]types.LoginLogListResponse, int64, error) {
	logs, err := receiver.logLoginModel.GetAdminList(req.Page, req.Limit)
	if err != nil {
		return nil, 0, err
	}
	var result []types.LoginLogListResponse
	for _, l := range logs.List {
		result = append(result, types.LoginLogListResponse{
			ID:       l.ID,
			Account:  l.Account,
			Browser:  l.Browser,
			Platform: l.Platform,
			LoginIP:  l.LoginIP,
			Status:   l.Status,
			LoginAt:  time.Unix(int64(l.LoginAt), 0).Format("2006-01-02 15:04:05"),
		})
	}

	return result, logs.Total, nil
}

func (receiver UserService) ListOperateLogs(req types.OperateLogRequest, userID int32) ([]types.OperateLogListResponse, int64, error) {
	logs, err := receiver.logOperateModel.GetAdminList(req.Page, req.Limit, req.Scope, userID)
	if err != nil {
		return nil, 0, err
	}

	var result []types.OperateLogListResponse
	for _, l := range logs.List {
		result = append(result, types.OperateLogListResponse{
			ID:         l.ID,
			Creator:    l.Creator.Username,
			Module:     l.Module,
			Action:     l.Action,
			HttpMethod: l.HTTPMethod,
			HttpCode:   l.HTTPCode,
			TimeTaken:  l.TimeTaken,
			Params:     l.Params,
		})
	}

	return result, logs.Total, nil
}
