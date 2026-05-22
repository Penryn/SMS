package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateCourseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建课程接口
func NewCreateCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCourseLogic {
	return &CreateCourseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateCourseLogic) CreateCourse(req *types.CreateCourseReq) error {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var course model.Course
	l.svcCtx.DBConn.Raw("INSERT INTO course (name, school_year,semester,hours,credit,class_id,exam_type) VALUES (?,?,?,?,?,?,?)", req.Name, req.SchoolYear, req.Semester, req.Hours, req.Credit, req.ClassID, req.ExamType).Scan(&course)
	return nil
}
