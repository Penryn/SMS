package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateTeachingLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建授课接口
func NewCreateTeachingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateTeachingLogic {
	return &CreateTeachingLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateTeachingLogic) CreateTeaching(req *types.CreateTeachingReq) error {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var teaching model.Teaching
	l.svcCtx.DBConn.Raw("INSERT INTO teaching (teacher_id, course_id) VALUES (?, ?)", req.TeacherID, req.CourseID).Scan(&teaching)
	return nil
}
