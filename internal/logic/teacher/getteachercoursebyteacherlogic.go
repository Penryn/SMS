package teacher

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTeacherCourseByTeacherLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取教师所授课程
func NewGetTeacherCourseByTeacherLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTeacherCourseByTeacherLogic {
	return &GetTeacherCourseByTeacherLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type teacherCourseList struct {
	TeacherID   string  `json:"teacher_id"`
	TeacherName string  `json:"teacher_name"`
	CourseID    int64   `json:"course_id"`
	CourseName  string  `json:"course_name"`
	ClassID     int64   `json:"class_id"`
	ClassName   string  `json:"class_name"`
	SchoolYear  int64   `json:"school_year"`
	Semester    int64   `json:"semester"`
	Hours       int64   `json:"hours"`
	ExamType    string  `json:"exam_type"`
	Credit      float64 `json:"credit"`
}

func (l *GetTeacherCourseByTeacherLogic) GetTeacherCourseByTeacher(req *types.GetTeacherCourseByTeacherReq) (resp *types.GetCourseByTeacherResp, err error) {
	courses := make([]teacherCourseList, 0)
	l.svcCtx.DBConn.Raw("SELECT * FROM select_teacher_courses(?,?,?)", req.TeacherID, req.Year, string(rune('0'+req.Semester))).Scan(&courses)
	courseList := make([]types.CourseListByTeacher, 0)
	for _, course := range courses {
		teachings := make([]model.Teaching, 0)
		l.svcCtx.DBConn.Raw("SELECT * FROM teaching WHERE course_id = ?", course.CourseID).Scan(&teachings)
		teachers := make([]types.TeacherListByTeacher, len(teachings))
		for j, teaching := range teachings {
			var teacher model.Teacher
			l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE teacher.teacher_id = ?", teaching.TeacherID).Scan(&teacher)
			if teacher == (model.Teacher{}) {
				return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
			}
			teachers[j] = types.TeacherListByTeacher{
				TeacherID:   teacher.ID,
				TeacherName: teacher.Name,
			}
		}
		courseList = append(courseList, types.CourseListByTeacher{
			CourseID:   course.CourseID,
			CourseName: course.CourseName,
			ClassID:    course.ClassID,
			ClassName:  course.ClassName,
			Credits:    course.Credit,
			SchoolYear: course.SchoolYear,
			Semester:   course.Semester,
			Hours:      course.Hours,
			ExamType:   course.ExamType,
			Teachers:   teachers,
		})
	}
	resp = &types.GetCourseByTeacherResp{
		Courses: courseList,
	}
	return
}
