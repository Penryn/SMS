package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateTeachingLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新授课接口
func NewUpdateTeachingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateTeachingLogic {
	return &UpdateTeachingLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateTeachingLogic) UpdateTeaching(req *types.UpdateTeachingReq) error {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var teaching model.Teaching
	err := l.svcCtx.DBConn.Raw("UPDATE teaching SET course_id = ?, teacher_id = ? WHERE id = ?", req.CourseID, req.TeacherID, req.ID).Scan(&teaching).Error
	if err != nil {
		return xerr.WithCode(xerr.ErrUnknown, "更新授课信息失败")
	}
	return nil
}
