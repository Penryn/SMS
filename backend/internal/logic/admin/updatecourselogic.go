package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateCourseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新课程接口
func NewUpdateCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateCourseLogic {
	return &UpdateCourseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateCourseLogic) UpdateCourse(req *types.UpdateCourseReq) error {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var course model.Course
	err := l.svcCtx.DBConn.Raw("UPDATE course SET name = ?, school_year = ?,semester =?, credit = ?,hours =?,class_id=?,exam_type=? WHERE id = ?", req.Name, req.SchoolYear, req.Semester, req.Credit, req.Hours, req.ClassID, req.ExamType, req.ID).Scan(&course).Error
	if err != nil {
		return xerr.WithCode(xerr.ErrUnknown, "更新课程信息失败")
	}
	return nil
}
