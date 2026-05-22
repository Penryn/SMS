package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetStudentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取学生信息接口
func NewGetStudentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetStudentLogic {
	return &GetStudentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetStudentLogic) GetStudent(req *types.GetStudentByAdminReq) (resp *types.GetStudentByAdminResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var student model.Student
	l.svcCtx.DBConn.Raw("SELECT * FROM student WHERE id = ?", req.ID).Scan(&student)
	if student == (model.Student{}) {
		return nil, xerr.WithCode(xerr.ErrUserNotFound, "学生不存在")
	}
	resp = &types.GetStudentByAdminResp{
		ID:        student.ID,
		Name:      student.Name,
		Gender:    student.Gender,
		Age:       student.Age,
		StudentID: student.StudentID,
		ClassID:   student.ClassID,
		CityID:    student.CityID,
	}
	return
}
