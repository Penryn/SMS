package student

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SelectCourseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 学生选课接口
func NewSelectCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SelectCourseLogic {
	return &SelectCourseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SelectCourseLogic) SelectCourse(req *types.SelectCourseReq) error {
	var student model.Student
	l.svcCtx.DBConn.Raw("SELECT * FROM student WHERE id = ?", req.StudentID).Scan(&student)
	if student == (model.Student{}) {
		return xerr.WithCode(xerr.ErrUserNotFound, "用户不存在")
	}
	l.svcCtx.DBConn.Raw("INSERT INTO score (student_id, course_id) VALUES (?, ?)", student.StudentID, req.CourseID).Scan(&student)
	return nil
}
