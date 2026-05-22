package student

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"
	"StudentManagement/internal/xerr"
	"context"
	"github.com/zeromicro/go-zero/core/logx"
)

type GetClassCourseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取班级课程列表接口
func NewGetClassCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetClassCourseLogic {
	return &GetClassCourseLogic{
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

func (l *GetClassCourseLogic) GetClassCourse(req *types.GetClassCourseReq) (resp *types.GetCourseResp, err error) {
	var class model.Class
	l.svcCtx.DBConn.Raw("SELECT * FROM class WHERE class.id = ?", req.ClassID).Scan(&class)
	if class == (model.Class{}) {
		return nil, xerr.WithCode(xerr.ErrClassNotFound, "班级不存在")
	}
	courses := make([]CourseList, 0)
	l.svcCtx.DBConn.Raw("SELECT * FROM select_class_course_schedule(?,?,?)", req.ClassID, req.Year, string(rune('0'+req.Semester))).Scan(&courses)
	courseList := make([]types.CourseList, 0)
	var scores []model.Score
	if req.StudentID != 0 {
		var student model.Student
		l.svcCtx.DBConn.Raw("SELECT * FROM student WHERE student.id = ?", req.StudentID).Scan(&student)
		if student == (model.Student{}) {
			return nil, xerr.WithCode(xerr.ErrUserNotFound, "学生不存在")
		}
		if student.ClassID != req.ClassID {
			return nil, xerr.WithCode(xerr.ErrUserNotInClass, "学生不属于该班级")
		}
		l.svcCtx.DBConn.Raw("SELECT * FROM score WHERE student_id = ?", student.StudentID).Scan(&scores)
	}
	for _, course := range courses {
		flag := false
		for _, score := range scores {
			if score.CourseID == course.CourseID {
				flag = true
				break
			}
		}
		if flag {
			continue
		}
		teachings := make([]model.Teaching, 0)
		l.svcCtx.DBConn.Raw("SELECT * FROM teaching WHERE course_id = ?", course.CourseID).Scan(&teachings)
		teachers := make([]types.TeacherList, len(teachings))
		for j, teaching := range teachings {
			var teacher model.Teacher
			l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE teacher.teacher_id = ?", teaching.TeacherID).Scan(&teacher)
			if teacher == (model.Teacher{}) {
				return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
			}
			teachers[j] = types.TeacherList{
				TeacherID:   teacher.ID,
				TeacherName: teacher.Name,
			}
		}
		courseList = append(courseList, types.CourseList{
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
	}

	resp = &types.GetCourseResp{
		Courses: courseList,
	}
	return
}
