package admin

import (
	"backend/internal/dao"
	"backend/internal/model"
	"backend/internal/types"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PermissionService struct {
	db                     *gorm.DB
	roleModel              *model.AdminRolesModel
	permissionModel        *model.AdminPermissionsModel
	departmentModel        *model.AdminDepartmentsModel
	jobModel               *model.AdminJobsModel
	roleHasPermissionModel *model.AdminRoleHasPermissionsModel
	roleHasDepartmentModel *model.AdminRoleHasDepartmentsModel
	moduleModel            *model.AdminModulesModel
}

func NewPermissionService(db *gorm.DB) *PermissionService {
	return &PermissionService{
		db:                     db,
		roleModel:              model.NewAdminRolesModel(db),
		permissionModel:        model.NewAdminPermissionsModel(db),
		departmentModel:        model.NewAdminDepartmentsModel(db),
		jobModel:               model.NewAdminJobsModel(db),
		roleHasPermissionModel: model.NewAdminRoleHasPermissionsModel(db),
		roleHasDepartmentModel: model.NewAdminRoleHasDepartmentsModel(db),
		moduleModel:            model.NewAdminModulesModel(db),
	}
}

func (receiver PermissionService) ListRoles(req types.RoleListRequest) ([]types.RoleListResponse, int64, error) {
	roles, err := receiver.roleModel.GetAdminList(req.ID, req.RoleName)
	if err != nil {
		return nil, 0, err
	}

	nodes := make([]types.RoleListResponse, 0, len(roles))
	for _, r := range roles {
		perms, _ := receiver.roleHasPermissionModel.PermissionIDsByRole(r.ID)
		nameMap, _ := receiver.permissionModel.NamesByIDs(perms)
		permNodes := make([]types.RoleNode, 0, len(perms))
		for _, pid := range perms {
			if name, ok := nameMap[pid]; ok {
				permNodes = append(permNodes, types.RoleNode{ID: pid, PermissionName: name})
			}
		}
		deptIDs, _ := receiver.roleHasDepartmentModel.DepartmentIDsByRole(r.ID)
		identify := ""
		if r.Identify != nil {
			identify = *r.Identify
		}
		desc := ""
		if r.Description != nil {
			desc = *r.Description
		}
		nodes = append(nodes, types.RoleListResponse{
			ID:          r.ID,
			ParentID:    r.ParentID,
			RoleName:    r.RoleName,
			Identify:    identify,
			Desc:        desc,
			Status:      1,
			CreatedAt:   formatTimePtr(r.CreatedAt),
			Permissions: permNodes,
			Departments: deptIDs,
		})
	}

	result := buildRoleTree(nodes, 0)
	return result, int64(len(nodes)), nil
}

func (receiver PermissionService) ShowRole(id int32, from string) (*types.RoleShowResponse, error) {
	r, err := receiver.roleModel.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("角色不存在")
		}
		return nil, errors.New("系统错误")
	}

	_ = from
	identify := ""
	if r.Identify != nil {
		identify = *r.Identify
	}
	desc := ""
	if r.Description != nil {
		desc = *r.Description
	}
	depts, _ := receiver.roleHasDepartmentModel.DepartmentIDsByRole(id)
	perms, _ := receiver.roleHasPermissionModel.PermissionIDsByRole(id)
	nameMap, _ := receiver.permissionModel.NamesByIDs(perms)
	permNodes := make([]types.RoleNode, 0, len(perms))
	for _, pid := range perms {
		if name, ok := nameMap[pid]; ok {
			permNodes = append(permNodes, types.RoleNode{ID: pid, PermissionName: name})
		}
	}
	return &types.RoleShowResponse{
		Id:          r.ID,
		ParentId:    r.ParentID,
		RoleName:    r.RoleName,
		Identify:    identify,
		Description: desc,
		Departments: depts,
		Permissions: permNodes,
		CreatedAt:   formatTimePtr(r.CreatedAt),
	}, nil
}

func (receiver PermissionService) CreateRole(req types.RoleUpdateRequest) (int32, error) {
	r := dao.AdminRole{
		RoleName:  req.RoleName,
		ParentID:  req.ParentID,
		DataRange: 1,
	}
	if req.Identify != "" {
		r.Identify = &req.Identify
	}
	if req.Description != "" {
		r.Description = &req.Description
	}

	var newID int32
	err := receiver.db.Transaction(func(tx *gorm.DB) error {
		if err := receiver.roleModel.Create(tx, &r); err != nil {
			return err
		}
		newID = r.ID
		if err := receiver.roleHasDepartmentModel.Replace(tx, newID, req.Departments); err != nil {
			return err
		}
		if err := receiver.roleHasPermissionModel.Replace(tx, newID, req.Permissions); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return newID, nil
}

func (receiver PermissionService) UpdateRole(id int32, req types.RoleUpdateRequest) error {
	r, err := receiver.roleModel.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("角色不存在")
		}
		return errors.New("系统错误")
	}

	r.RoleName = req.RoleName
	r.ParentID = req.ParentID
	r.DataRange = 1
	if req.Identify == "" {
		r.Identify = nil
	} else {
		r.Identify = &req.Identify
	}
	if req.Description == "" {
		r.Description = nil
	} else {
		r.Description = &req.Description
	}

	return receiver.db.Transaction(func(tx *gorm.DB) error {
		if err := receiver.roleModel.Save(tx, &r); err != nil {
			return err
		}
		if req.Departments != nil {
			if err := receiver.roleHasDepartmentModel.Replace(tx, id, req.Departments); err != nil {
				return err
			}
		}
		if req.Permissions != nil {
			if err := receiver.roleHasPermissionModel.Replace(tx, id, req.Permissions); err != nil {
				return err
			}
		}
		return nil
	})
}

func (receiver PermissionService) DeleteRole(id int32) error {
	return receiver.db.Transaction(func(tx *gorm.DB) error {
		if err := receiver.roleHasDepartmentModel.DeleteByRoleID(tx, id); err != nil {
			return err
		}
		if err := receiver.roleHasPermissionModel.DeleteByRoleID(tx, id); err != nil {
			return err
		}
		return receiver.roleModel.DeleteByID(tx, id)
	})
}

func (receiver PermissionService) ToggleRole(id int32) error {
	if id <= 0 {
		return errors.New("参数错误")
	}
	return receiver.roleModel.ToggleDeletedByID(id)
}

func (receiver PermissionService) ListPermissions(req types.PermissionListRequest) ([]types.PermissionListResponse, int64, error) {
	perms, err := receiver.permissionModel.ListForTree(req.PermissionName, req.From)
	if err != nil {
		return nil, 0, err
	}
	list := buildPermissionTree(perms, 0)
	return list, int64(len(perms)), nil
}

func (receiver PermissionService) ShowPermission(id int32) (*types.PermissionShowResponse, error) {
	p, err := receiver.permissionModel.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("菜单不存在")
		}
		return nil, errors.New("系统错误")
	}
	return &types.PermissionShowResponse{
		ID:             p.ID,
		ParentID:       p.ParentID,
		PermissionName: p.PermissionName,
		Type:           p.Type,
		Icon:           p.Icon,
		Component:      p.Component,
		Module:         p.Module,
		PermissionMark: p.PermissionMark,
		Route:          p.Route,
		Redirect:       strPtrValue(p.Redirect),
		Keepalive:      p.Keepalive,
		Hidden:         p.Hidden,
		ActiveMenu:     p.ActiveMenu,
		Sort:           p.Sort,
		CreatedAt:      formatTimePtr(p.CreatedAt),
	}, nil
}

func (receiver PermissionService) CreatePermission(req types.PermissionUpdateRequest) (int32, error) {
	if req.Actions {
		if req.ParentID <= 0 {
			return 0, errors.New("参数错误")
		}

		parent, err := receiver.permissionModel.GetByID(req.ParentID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return 0, errors.New("菜单不存在")
			}
			return 0, errors.New("系统错误")
		}
		if parent.Type == 3 {
			return 0, errors.New("按钮权限不支持生成 actions")
		}

		moduleName := strings.TrimSpace(parent.Module)
		if moduleName == "" {
			moduleName = "default"
		}
		controllerMark := strings.TrimSpace(parent.PermissionMark)
		if controllerMark == "" {
			controllerMark = moduleName
		}

		actions := []struct {
			Name string
			Mark string
			Sort int32
		}{
			{Name: "列表", Mark: controllerMark + "@index", Sort: 1},
			{Name: "新增", Mark: controllerMark + "@store", Sort: 2},
			{Name: "读取", Mark: controllerMark + "@show", Sort: 3},
			{Name: "更新", Mark: controllerMark + "@update", Sort: 4},
			{Name: "删除", Mark: controllerMark + "@destroy", Sort: 5},
		}

		txErr := receiver.db.Transaction(func(tx *gorm.DB) error {
			for _, a := range actions {
				var existed dao.AdminPermission
				findErr := tx.
					Model(&dao.AdminPermission{}).
					Where("deleted_at IS NULL").
					Where("parent_id = ?", req.ParentID).
					Where("type = 3").
					Where("module = ?", moduleName).
					Where("permission_mark = ?", a.Mark).
					First(&existed).
					Error

				if findErr != nil && !errors.Is(findErr, gorm.ErrRecordNotFound) {
					return findErr
				}

				if errors.Is(findErr, gorm.ErrRecordNotFound) {
					p := dao.AdminPermission{
						ParentID:       req.ParentID,
						PermissionName: a.Name,
						Route:          "",
						Icon:           "",
						Module:         moduleName,
						PermissionMark: a.Mark,
						Component:      "",
						Redirect:       nil,
						Keepalive:      1,
						Type:           3,
						Hidden:         1,
						Sort:           a.Sort,
						ActiveMenu:     "",
					}
					if err := receiver.permissionModel.Create(tx, &p); err != nil {
						return err
					}
					continue
				}

				existed.ParentID = req.ParentID
				existed.PermissionName = a.Name
				existed.Route = ""
				existed.Icon = ""
				existed.Module = moduleName
				existed.PermissionMark = a.Mark
				existed.Component = ""
				existed.Redirect = nil
				existed.Keepalive = 1
				existed.Type = 3
				existed.Hidden = 1
				existed.Sort = a.Sort
				existed.ActiveMenu = ""

				if err := receiver.permissionModel.Save(tx, &existed); err != nil {
					return err
				}
			}
			return nil
		})
		if txErr != nil {
			return 0, txErr
		}
		return req.ParentID, nil
	}

	if strings.TrimSpace(req.PermissionName) == "" {
		return 0, errors.New("菜单名称必须填写")
	}

	moduleName := req.Module
	if moduleName == "" {
		moduleName = "default"
	}
	keepalive := req.Keepalive
	if keepalive == 0 {
		keepalive = 1
	}
	ptype := req.Type
	if ptype == 0 {
		ptype = 1
	}
	hidden := req.Hidden
	if hidden == 0 {
		hidden = 1
	}
	sortNo := req.Sort
	if sortNo == 0 {
		sortNo = 1
	}

	p := dao.AdminPermission{
		ParentID:       req.ParentID,
		PermissionName: req.PermissionName,
		Route:          req.Route,
		Icon:           req.Icon,
		Module:         moduleName,
		PermissionMark: req.PermissionMark,
		Component:      req.Component,
		Keepalive:      keepalive,
		Type:           ptype,
		Hidden:         hidden,
		Sort:           sortNo,
		ActiveMenu:     req.ActiveMenu,
	}
	if req.Redirect != "" {
		p.Redirect = &req.Redirect
	}

	if err := receiver.db.Transaction(func(tx *gorm.DB) error {
		return receiver.permissionModel.Create(tx, &p)
	}); err != nil {
		return 0, err
	}
	return p.ID, nil
}

func (receiver PermissionService) UpdatePermission(id int32, req types.PermissionUpdateRequest) error {
	p, err := receiver.permissionModel.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("菜单不存在")
		}
		return errors.New("系统错误")
	}

	if strings.TrimSpace(req.PermissionName) == "" {
		return errors.New("菜单名称必须填写")
	}

	moduleName := req.Module
	if moduleName == "" {
		moduleName = p.Module
	}
	keepalive := req.Keepalive
	if keepalive == 0 {
		keepalive = p.Keepalive
	}
	ptype := req.Type
	if ptype == 0 {
		ptype = p.Type
	}
	hidden := req.Hidden
	if hidden == 0 {
		hidden = p.Hidden
	}
	sortNo := req.Sort
	if sortNo == 0 {
		sortNo = p.Sort
	}

	p.ParentID = req.ParentID
	p.PermissionName = req.PermissionName
	p.Route = req.Route
	p.Icon = req.Icon
	p.Module = moduleName
	p.PermissionMark = req.PermissionMark
	p.Component = req.Component
	if req.Redirect == "" {
		p.Redirect = nil
	} else {
		p.Redirect = &req.Redirect
	}
	p.Keepalive = keepalive
	p.Type = ptype
	p.Hidden = hidden
	p.Sort = sortNo
	p.ActiveMenu = req.ActiveMenu

	return receiver.db.Transaction(func(tx *gorm.DB) error {
		return receiver.permissionModel.Save(tx, &p)
	})
}

func (receiver PermissionService) DeletePermission(id int32) error {
	return receiver.db.Transaction(func(tx *gorm.DB) error {
		return receiver.permissionModel.DeleteByID(tx, id)
	})
}

func (receiver PermissionService) TogglePermission(id int32) error {
	if id <= 0 {
		return errors.New("参数错误")
	}
	return receiver.permissionModel.ToggleHiddenByID(id)
}

func (receiver PermissionService) ListDepartments(req types.DepartmentListRequest) ([]types.DepartmentListResponse, int64, error) {
	items, err := receiver.departmentModel.ListByNameLike(req.DepartmentName)
	if err != nil {
		return nil, 0, err
	}
	list := buildDepartmentTree(items, 0)
	return list, int64(len(items)), nil
}

func (receiver PermissionService) ShowDepartment(id int32) (*types.DepartmentShowResponse, error) {
	d, err := receiver.departmentModel.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("部门不存在")
		}
		return nil, errors.New("系统错误")
	}
	return &types.DepartmentShowResponse{
		Id:             d.ID,
		ParentId:       d.ParentID,
		DepartmentName: d.DepartmentName,
		Principal:      strPtrValue(d.Principal),
		Mobile:         strPtrValue(d.Mobile),
		Email:          strPtrValue(d.Email),
		Status:         d.Status,
		Sort:           d.Sort,
		CreatedAt:      formatTimePtr(d.CreatedAt),
	}, nil
}

func (receiver PermissionService) CreateDepartment(req types.DepartmentUpdateRequest) (int32, error) {
	sortNo := req.Sort
	if sortNo == 0 {
		sortNo = 1
	}
	status := req.Status
	if status == 0 {
		status = 1
	}
	d := dao.AdminDepartment{
		ParentID:       req.ParentID,
		DepartmentName: req.DepartmentName,
		Status:         status,
		Sort:           sortNo,
	}
	if req.Principal != "" {
		d.Principal = &req.Principal
	}
	if req.Mobile != "" {
		d.Mobile = &req.Mobile
	}
	if req.Email != "" {
		d.Email = &req.Email
	}

	if err := receiver.db.Transaction(func(tx *gorm.DB) error {
		return receiver.departmentModel.Create(tx, &d)
	}); err != nil {
		return 0, err
	}
	return d.ID, nil
}

func (receiver PermissionService) UpdateDepartment(id int32, req types.DepartmentUpdateRequest) error {
	d, err := receiver.departmentModel.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("部门不存在")
		}
		return errors.New("系统错误")
	}

	sortNo := req.Sort
	if sortNo == 0 {
		sortNo = d.Sort
	}
	status := req.Status
	if status == 0 {
		status = d.Status
	}

	d.ParentID = req.ParentID
	d.DepartmentName = req.DepartmentName
	if req.Principal == "" {
		d.Principal = nil
	} else {
		d.Principal = &req.Principal
	}
	if req.Mobile == "" {
		d.Mobile = nil
	} else {
		d.Mobile = &req.Mobile
	}
	if req.Email == "" {
		d.Email = nil
	} else {
		d.Email = &req.Email
	}
	d.Sort = sortNo
	d.Status = status

	return receiver.db.Transaction(func(tx *gorm.DB) error {
		return receiver.departmentModel.Save(tx, &d)
	})
}

func (receiver PermissionService) DeleteDepartment(id int32) error {
	return receiver.db.Transaction(func(tx *gorm.DB) error {
		return receiver.departmentModel.DeleteByID(tx, id)
	})
}

func (receiver PermissionService) ToggleDepartment(id int32) error {
	if id <= 0 {
		return errors.New("参数错误")
	}
	return receiver.departmentModel.ToggleStatusByID(id)
}

func (receiver PermissionService) ListJobs(req types.JobListRequest) ([]types.JobListResponse, int64, error) {
	pageData, err := receiver.jobModel.GetAdminListWithName(req.Page, req.Limit, req.JobName)
	if err != nil {
		return nil, 0, err
	}
	out := make([]types.JobListResponse, 0, len(pageData.List))
	for _, j := range pageData.List {
		out = append(out, types.JobListResponse{
			Id:          j.ID,
			JobName:     j.JobName,
			Coding:      strPtrValue(j.Coding),
			Status:      j.Status,
			Sort:        j.Sort,
			Description: strPtrValue(j.Description),
			CreatedAt:   formatTimePtr(j.CreatedAt),
		})
	}
	return out, pageData.Total, nil
}

func (receiver PermissionService) ShowJob(id int32) (*types.JobListResponse, error) {
	j, err := receiver.jobModel.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("岗位不存在")
		}
		return nil, errors.New("系统错误")
	}
	return &types.JobListResponse{
		Id:          j.ID,
		JobName:     j.JobName,
		Coding:      strPtrValue(j.Coding),
		Status:      j.Status,
		Sort:        j.Sort,
		Description: strPtrValue(j.Description),
		CreatedAt:   formatTimePtr(j.CreatedAt),
	}, nil
}

func (receiver PermissionService) CreateJob(req types.JobUpdateRequest) (int32, error) {
	sortNo := req.Sort
	if sortNo == 0 {
		sortNo = 1
	}
	status := req.Status
	if status == 0 {
		status = 1
	}
	j := dao.AdminJob{
		JobName: req.JobName,
		Status:  status,
		Sort:    sortNo,
	}
	if req.Coding != "" {
		j.Coding = &req.Coding
	}
	if req.Description != "" {
		j.Description = &req.Description
	}

	if err := receiver.db.Transaction(func(tx *gorm.DB) error {
		return receiver.jobModel.Create(tx, &j)
	}); err != nil {
		return 0, err
	}
	return j.ID, nil
}

func (receiver PermissionService) UpdateJob(id int32, req types.JobUpdateRequest) error {
	j, err := receiver.jobModel.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("岗位不存在")
		}
		return errors.New("系统错误")
	}

	sortNo := req.Sort
	if sortNo == 0 {
		sortNo = j.Sort
	}
	status := req.Status
	if status == 0 {
		status = j.Status
	}

	j.JobName = req.JobName
	if req.Coding == "" {
		j.Coding = nil
	} else {
		j.Coding = &req.Coding
	}
	j.Status = status
	j.Sort = sortNo
	if req.Description == "" {
		j.Description = nil
	} else {
		j.Description = &req.Description
	}

	return receiver.db.Transaction(func(tx *gorm.DB) error {
		return receiver.jobModel.Save(tx, &j)
	})
}

func (receiver PermissionService) DeleteJob(id int32) error {
	return receiver.db.Transaction(func(tx *gorm.DB) error {
		return receiver.jobModel.DeleteByID(tx, id)
	})
}

func (receiver PermissionService) ToggleJob(id int32) error {
	if id <= 0 {
		return errors.New("参数错误")
	}
	return receiver.jobModel.ToggleStatusByID(id)
}

func buildRoleTree(rows []types.RoleListResponse, parentID int32) []types.RoleListResponse {
	out := make([]types.RoleListResponse, 0)
	for _, r := range rows {
		if r.ParentID != parentID {
			continue
		}
		node := r
		children := buildRoleTree(rows, r.ID)
		if len(children) > 0 {
			node.Children = children
		}
		out = append(out, node)
	}
	return out
}

func permissionShowResponse(p dao.AdminPermission) types.PermissionShowResponse {
	return types.PermissionShowResponse{
		ID:             p.ID,
		ParentID:       p.ParentID,
		PermissionName: p.PermissionName,
		Type:           p.Type,
		Icon:           p.Icon,
		Component:      p.Component,
		Module:         p.Module,
		PermissionMark: p.PermissionMark,
		Route:          p.Route,
		Redirect:       strPtrValue(p.Redirect),
		Keepalive:      p.Keepalive,
		Hidden:         p.Hidden,
		ActiveMenu:     p.ActiveMenu,
		Sort:           p.Sort,
		CreatedAt:      formatTimePtr(p.CreatedAt),
	}
}

func buildPermissionTree(perms []dao.AdminPermission, parentID int32) []types.PermissionListResponse {
	out := make([]types.PermissionListResponse, 0)
	for _, p := range perms {
		if p.ParentID != parentID || p.Type == 3 {
			continue
		}
		actions := make([]types.PermissionActions, 0)
		for _, a := range perms {
			if a.ParentID == p.ID && a.Type == 3 {
				actions = append(actions, types.PermissionActions{
					ID:             a.ID,
					PermissionName: a.PermissionName,
					PermissionMark: a.PermissionMark,
				})
			}
		}
		node := types.PermissionListResponse{
			PermissionShowResponse: permissionShowResponse(p),
			Actions:                actions,
		}
		children := buildPermissionTree(perms, p.ID)
		if len(children) > 0 {
			node.Children = children
		}
		out = append(out, node)
	}
	return out
}

func buildDepartmentTree(rows []dao.AdminDepartment, parentID int32) []types.DepartmentListResponse {
	out := make([]types.DepartmentListResponse, 0)
	for _, d := range rows {
		if d.ParentID != parentID {
			continue
		}
		node := types.DepartmentListResponse{
			DepartmentShowResponse: types.DepartmentShowResponse{
				Id:             d.ID,
				ParentId:       d.ParentID,
				DepartmentName: d.DepartmentName,
				Principal:      strPtrValue(d.Principal),
				Mobile:         strPtrValue(d.Mobile),
				Email:          strPtrValue(d.Email),
				Status:         d.Status,
				Sort:           d.Sort,
				CreatedAt:      formatTimePtr(d.CreatedAt),
			},
		}
		children := buildDepartmentTree(rows, d.ID)
		if len(children) > 0 {
			node.Children = children
		}
		out = append(out, node)
	}
	return out
}

func strPtrValue(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func formatTimePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

func (receiver PermissionService) ListModules() ([]types.ModulesListResponse, int64, error) {
	rows, err := receiver.moduleModel.GetList()
	if err != nil {
		return nil, 0, errors.New("系统错误")
	}
	out := make([]types.ModulesListResponse, 0)
	for _, r := range rows {
		out = append(out, types.ModulesListResponse{
			ID:          r.ID,
			Name:        r.Name,
			Identifier:  r.Identifier,
			Description: strPtrValue(r.Description),
		})
	}
	return out, int64(len(rows)), nil
}

func (receiver PermissionService) ShowModules(id int32) (*types.ModulesListResponse, error) {
	moduleInfo, err := receiver.moduleModel.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("模块不存在")
		}
		return nil, errors.New("系统错误")
	}
	return &types.ModulesListResponse{
		ID:          moduleInfo.ID,
		Name:        moduleInfo.Name,
		Identifier:  moduleInfo.Identifier,
		Description: strPtrValue(moduleInfo.Description),
	}, nil
}

func (receiver PermissionService) CreateModules(req types.ModulesCreateRequest) (int32, error) {
	moduleInfo, err := receiver.moduleModel.GetByIdentifier(req.Identifier)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, errors.New("系统错误")
	}
	if moduleInfo != nil {
		return 0, errors.New("模块已存在")
	}

	newModule := dao.AdminModule{
		Name:        req.Name,
		Identifier:  req.Identifier,
		Description: &req.Description,
	}

	err = receiver.db.Transaction(func(tx *gorm.DB) error {
		return receiver.moduleModel.Create(tx, &newModule)
	})
	if err != nil {
		return 0, errors.New("系统错误")
	}
	return newModule.ID, nil
}

func (receiver PermissionService) UpdateModules(id int32, req types.ModulesUpdateRequest) error {
	moduleInfo, err := receiver.moduleModel.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("模块不存在")
		}
		return errors.New("系统错误")
	}

	moduleInfo.Name = req.Name
	moduleInfo.Description = &req.Description
	return receiver.db.Transaction(func(tx *gorm.DB) error {
		return receiver.moduleModel.Save(tx, moduleInfo)
	})
}

func (receiver PermissionService) DeleteModules(id int32) error {
	moduleInfo, err := receiver.moduleModel.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("模块不存在")
		}
		return errors.New("系统错误")
	}
	if moduleInfo.Identifier == "permissions" {
		return errors.New("权限管理模块不可删除")
	}
	return receiver.db.Transaction(func(tx *gorm.DB) error {
		return receiver.moduleModel.DeleteByID(tx, id)
	})
}

func (receiver PermissionService) OptionsModules() ([]types.LabelValueResponse, error) {
	rows, err := receiver.moduleModel.GetList()
	if err != nil {
		return nil, errors.New("系统错误")
	}
	out := make([]types.LabelValueResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, types.LabelValueResponse{
			Label: r.Name,
			Value: r.Identifier,
		})
	}
	return out, nil
}

func (receiver PermissionService) OptionsComponents(identifier string) ([]types.LabelValueResponse, error) {
	out := make([]types.LabelValueResponse, 0)
	out = append(out, types.LabelValueResponse{
		Label: "layout",
		Value: "/layout/index.vue",
	})

	var identifiers []string
	if identifier != "" {
		identifiers = []string{identifier}
	} else {
		return out, nil
	}

	viewsDir, err := resolveAdminViewsDir()
	if err != nil {
		return nil, err
	}

	seenRoute := make(map[string]struct{})

	for _, id := range identifiers {
		dirPath := filepath.Join(viewsDir, id)
		info, statErr := os.Stat(dirPath)
		if statErr != nil || !info.IsDir() {
			continue
		}
		walkErr := filepath.WalkDir(dirPath, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				return nil
			}
			if strings.ToLower(filepath.Ext(d.Name())) != ".vue" {
				return nil
			}
			rel, relErr := filepath.Rel(viewsDir, path)
			if relErr != nil {
				return relErr
			}
			route := "/" + filepath.ToSlash(rel)
			if _, ok := seenRoute[route]; ok {
				return nil
			}
			seenRoute[route] = struct{}{}
			out = append(out, types.LabelValueResponse{
				Label: rel,
				Value: route,
			})
			return nil
		})
		if walkErr != nil {
			return nil, walkErr
		}
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].Value < out[j].Value
	})
	return out, nil
}

func resolveAdminViewsDir() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	candidates := []string{
		filepath.Join(wd, "admin", "src", "views"),
		filepath.Join(wd, "..", "admin", "src", "views"),
		filepath.Join(wd, "..", "..", "admin", "src", "views"),
	}
	for _, p := range candidates {
		info, statErr := os.Stat(p)
		if statErr == nil && info.IsDir() {
			return p, nil
		}
	}
	return "", errors.New("views目录不存在")
}

func (receiver PermissionService) OptionsControllers(identifier string) ([]types.LabelValueResponse, error) {
	if identifier == "" {
		return []types.LabelValueResponse{}, nil
	}

	viewsDir, err := resolveAdminViewsDir()
	if err != nil {
		return nil, err
	}

	dirPath := filepath.Join(viewsDir, identifier)
	info, statErr := os.Stat(dirPath)
	if statErr != nil || !info.IsDir() {
		return []types.LabelValueResponse{}, nil
	}

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]struct{})
	out := make([]types.LabelValueResponse, 0)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		out = append(out, types.LabelValueResponse{
			Label: name,
			Value: name,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].Value < out[j].Value
	})
	return out, nil
}
