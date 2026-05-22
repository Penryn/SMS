package student

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateStudentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改学生信息接口
func NewUpdateStudentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateStudentLogic {
	return &UpdateStudentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateStudentLogic) UpdateStudent(req *types.UpdateStudentReq) error {
	var student model.Student
	l.svcCtx.DBConn.Raw("SELECT * FROM student WHERE id = ?", req.ID).Scan(&student)
	if student == (model.Student{}) {
		return xerr.WithCode(xerr.ErrUserNotFound, "用户不存在")
	}
	if req.Name == "" {
		req.Name = student.Name
	}
	if req.Gender == "" {
		req.Gender = student.Gender
	}
	if req.Age == 0 {
		req.Age = student.Age
	}
	if req.CityID == 0 {
		req.CityID = student.CityID
	}
	// 更新学生信息
	l.svcCtx.DBConn.Raw("UPDATE student SET name=?,gender=?,age=?,city_id=? where id =?", req.Name, req.Gender, req.Age, req.CityID, req.ID).Scan(&student)
	return nil
}
