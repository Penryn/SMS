package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateClassLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建班级接口
func NewCreateClassLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateClassLogic {
	return &CreateClassLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateClassLogic) CreateClass(req *types.CreateClassReq) error {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var class model.Class
	l.svcCtx.DBConn.Raw("INSERT INTO class (name, department_id) VALUES (?, ?)", req.Name, req.DepartmentID).Scan(&class)
	return nil
}
