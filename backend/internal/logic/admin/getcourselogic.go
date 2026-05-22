package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCourseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取课程信息接口
func NewGetCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCourseLogic {
	return &GetCourseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCourseLogic) GetCourse(req *types.GetCourseReq) (resp *types.GetCourseByAdminResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var course model.Course
	l.svcCtx.DBConn.Raw("SELECT * FROM course WHERE id = ?", req.ID).Scan(&course)
	if course == (model.Course{}) {
		return nil, xerr.WithCode(xerr.ErrCourseNotFound, "课程不存在")
	}
	resp = &types.GetCourseByAdminResp{
		ID:         course.ID,
		Name:       course.Name,
		ClassID:    course.ClassID,
		SchoolYear: course.SchoolYear,
		Semester:   course.Semester,
		Credit:     course.Credit,
		Hours:      course.Hours,
		ExamType:   course.ExamType,
	}
	return
}
