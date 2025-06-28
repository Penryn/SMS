package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetDepartmentListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取部门列表接口
func NewGetDepartmentListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDepartmentListLogic {
	return &GetDepartmentListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetDepartmentListLogic) GetDepartmentList(req *types.GetDepartmentListReq) (resp *types.GetDepartmentListResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var departmentList []model.Department
	l.svcCtx.DBConn.Raw("SELECT * FROM department").Scan(&departmentList)
	departments := make([]types.DepartmentListItem, 0, len(departmentList))
	for _, department := range departmentList {
		departments = append(departments, types.DepartmentListItem{
			ID:   department.ID,
			Name: department.Name,
		})
	}
	resp = &types.GetDepartmentListResp{
		List: departments,
	}
	return
}
