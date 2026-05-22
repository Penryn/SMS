package teacher

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetStudentScoreLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 设置学生成绩
func NewSetStudentScoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetStudentScoreLogic {
	return &SetStudentScoreLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SetStudentScoreLogic) SetStudentScore(req *types.SetStudentScoreReq) error {
	// 检查教师是否存在
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.TeacherID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	// 检查学生是否存在
	var student model.Student
	l.svcCtx.DBConn.Raw("SELECT * FROM student WHERE id = ?", req.StudentID).Scan(&student)
	if student == (model.Student{}) {
		return xerr.WithCode(xerr.ErrUserNotFound, "学生不存在")
	}
	// 检查课程是否存在
	var course model.Course
	l.svcCtx.DBConn.Raw("SELECT * FROM course WHERE id = ?", req.CourseID).Scan(&course)
	if course == (model.Course{}) {
		return xerr.WithCode(xerr.ErrCourseNotFound, "课程不存在")
	}
	// 检查成绩是否已存在
	var score model.Score
	// 插入成绩记录
	l.svcCtx.DBConn.Raw("UPDATE score SET score = ? WHERE student_id = ? AND course_id = ?", req.Score, student.StudentID, req.CourseID).Scan(&score)
	return nil
}
