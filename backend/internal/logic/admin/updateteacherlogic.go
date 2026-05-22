package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateTeacherLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新教师接口
func NewUpdateTeacherLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateTeacherLogic {
	return &UpdateTeacherLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateTeacherLogic) UpdateTeacher(req *types.UpdateTeacherReq) error {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var targetTeacher model.Teacher
	err := l.svcCtx.DBConn.Raw("UPDATE teacher SET name = ?,gender=?,age=?,title=?,phone=? WHERE id = ?", req.Name, req.Gender, req.Age, req.Title, req.Phone, req.ID).Scan(&targetTeacher).Error
	if err != nil {
		return xerr.WithCode(xerr.ErrUnknown, "更新教师信息失败")
	}
	return nil
}
