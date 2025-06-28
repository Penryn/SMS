package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCourseListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取课程列表接口
func NewGetCourseListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCourseListLogic {
	return &GetCourseListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCourseListLogic) GetCourseList(req *types.GetCourseListReq) (resp *types.GetCourseListResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var courseList []model.Course
	l.svcCtx.DBConn.Raw("SELECT * FROM course WHERE class_id = ?", req.ClassID).Scan(&courseList)
	courses := make([]types.CourseListItem, 0, len(courseList))
	for _, course := range courseList {
		courses = append(courses, types.CourseListItem{
			ID:         course.ID,
			Name:       course.Name,
			ClassID:    course.ClassID,
			SchoolYear: course.SchoolYear,
			Semester:   course.Semester,
			Credit:     course.Credit,
			Hours:      course.Hours,
			ExamType:   course.ExamType,
		})
	}
	resp = &types.GetCourseListResp{
		List: courses,
	}
	return
}
