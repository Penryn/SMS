package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetClassCourseListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取班级的课程列表
func NewGetClassCourseListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetClassCourseListLogic {
	return &GetClassCourseListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type CourseList struct {
	CourseID   int64   `json:"course_id"`
	CourseName string  `json:"course_name"`
	Credit     float64 `json:"credit"`
	SchoolYear int64   `json:"school_year"`
	Semester   int64   `json:"semester"`
	Hours      int64   `json:"hours"`
	ExamType   string  `json:"exam_type"`
}

func (l *GetClassCourseListLogic) GetClassCourseList(req *types.GetClassCourseListReq) (resp *types.GetCourseListResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var class model.Class
	l.svcCtx.DBConn.Raw("SELECT * FROM class WHERE class.id = ?", req.ClassID).Scan(&class)
	if class == (model.Class{}) {
		return nil, xerr.WithCode(xerr.ErrClassNotFound, "班级不存在")
	}
	courses := make([]CourseList, 0)
	l.svcCtx.DBConn.Raw("SELECT * FROM select_class_course_schedule(?,?,?)", req.ClassID, req.SchoolYear, string(rune('0'+req.Semester))).Scan(&courses)
	courseList := make([]types.GetCourseListItem, 0)
	for _, course := range courses {
		teachings := make([]model.Teaching, 0)
		l.svcCtx.DBConn.Raw("SELECT * FROM teaching WHERE course_id = ?", course.CourseID).Scan(&teachings)
		teachers := make([]types.TeacherItem, len(teachings))
		for j, teaching := range teachings {
			var teacher model.Teacher
			l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE teacher.teacher_id = ?", teaching.TeacherID).Scan(&teacher)
			if teacher == (model.Teacher{}) {
				return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
			}
			teachers[j] = types.TeacherItem{
				TeacherID:   teacher.ID,
				TeacherName: teacher.Name,
			}
		}
		courseList = append(courseList, types.GetCourseListItem{
			CourseID:   course.CourseID,
			CourseName: course.CourseName,
			ClassID:    class.ID,
			ClassName:  class.Name,
			Credits:    course.Credit,
			SchoolYear: course.SchoolYear,
			Semester:   course.Semester,
			Hours:      course.Hours,
			ExamType:   course.ExamType,
			Teachers:   teachers,
		})
		resp = &types.GetCourseListResp{
			List: courseList,
		}
	}
	return
}
