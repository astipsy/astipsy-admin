package admin

import (
	"backend/internal/dao"
	"backend/internal/model"
	"backend/internal/tools"
	"backend/internal/types"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type AuthService struct {
	db                *gorm.DB
	usersModel        *model.AdminUsersModel
	logLoginModel     *model.AdminLogLoginModel
	permissionModel   *model.AdminPermissionsModel
	userHasRolesModel *model.AdminUserHasRolesModel
}

func NewAuthService(db *gorm.DB) *AuthService {
	return &AuthService{
		db:                db,
		usersModel:        model.NewAdminUsersModel(db),
		logLoginModel:     model.NewAdminLogLoginModel(db),
		permissionModel:   model.NewAdminPermissionsModel(db),
		userHasRolesModel: model.NewAdminUserHasRolesModel(db),
	}
}

func (receiver AuthService) Login(req *types.LoginRequest, loginIP string) (string, error) {
	if req.Email == "" || req.Password == "" {
		return "", errors.New("账户或密码不能为空")
	}

	userInfo, err := receiver.usersModel.GetByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", errors.New("账户不存在")
		}
		return "", errors.New("系统错误")
	}

	if userInfo.Status != 1 {
		return "", errors.New("账户被禁用")
	}

	ok := tools.CheckPasswordHash(req.Password, userInfo.Password)
	if !ok {
		return "", errors.New("密码错误")
	}

	nowTime := time.Now()

	token := fmt.Sprintf("token-%d-%d", userInfo.ID, nowTime.UnixNano())

	userInfo.RememberToken = &token
	userInfo.LoginIP = &loginIP
	userInfo.LoginAt = &nowTime
	userInfo.UpdatedAt = &nowTime
	_ = receiver.usersModel.Save(nil, userInfo)

	return token, nil
}

func (receiver AuthService) Logout(userID int32) {
	_ = receiver.usersModel.LogoutByID(userID)
}

func (receiver AuthService) Online(userID int32) (*types.OnlineResponse, error) {
	userInfo, err := receiver.usersModel.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("账户不存在")
		}
		return nil, errors.New("系统错误")
	}

	roleIDs, roleNames, err := receiver.userHasRolesModel.RoleIDsAndIdentifiesByUserID(userInfo.ID)
	if err != nil {
		return nil, errors.New("系统错误")
	}

	var perms []dao.AdminPermission
	if userInfo.ID == 1 {
		perms, err = receiver.permissionModel.ListAll()
		if err != nil {
			return nil, errors.New("系统错误")
		}
	} else {
		perms, err = receiver.permissionModel.ListByRoleIDs(roleIDs)
		if err != nil {
			return nil, errors.New("系统错误")
		}
	}

	permissions := make([]types.OnlinePermissionResponse, 0, len(perms))
	for _, p := range perms {
		permissions = append(permissions, permissionFlatMap(p))
	}
	avatar := ""
	if userInfo.Avatar != nil {
		avatar = *userInfo.Avatar
	}
	remember := ""
	if userInfo.RememberToken != nil {
		remember = *userInfo.RememberToken
	}

	return &types.OnlineResponse{
		ID:            userInfo.ID,
		Username:      userInfo.Username,
		Email:         userInfo.Email,
		Avatar:        avatar,
		Permissions:   permissions,
		Roles:         roleNames,
		RememberToken: remember,
		Status:        userInfo.Status,
		From:          "db",
	}, nil

}

func permissionFlatMap(p dao.AdminPermission) types.OnlinePermissionResponse {
	redirect := ""
	if p.Redirect != nil {
		redirect = *p.Redirect
	}
	return types.OnlinePermissionResponse{
		ID:             p.ID,
		ParentID:       p.ParentID,
		PermissionName: p.PermissionName,
		Type:           p.Type,
		Icon:           p.Icon,
		Component:      p.Component,
		Module:         p.Module,
		PermissionMark: p.PermissionMark,
		Route:          p.Route,
		Redirect:       redirect,
		Keepalive:      p.Keepalive,
		Hidden:         p.Hidden,
		ActiveMenu:     p.ActiveMenu,
	}
}

func (receiver AuthService) UpdateOnline(req *types.UserOnlineUpdateRequest, userID int32) error {
	userInfo, err := receiver.usersModel.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("账户不存在")
		}
		return errors.New("系统错误")
	}

	if req.Password != "" {
		password, err := tools.HashPassword(req.Password)
		if err != nil {
			return errors.New("系统错误")
		}
		userInfo.Password = password
	}

	userInfo.Username = req.Username
	userInfo.Email = req.Email
	userInfo.Avatar = &req.Avatar

	_ = receiver.usersModel.Save(nil, userInfo)

	return nil
}
