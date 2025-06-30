package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateTeacherLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建教师接口
func NewCreateTeacherLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateTeacherLogic {
	return &CreateTeacherLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateTeacherLogic) CreateTeacher(req *types.CreateTeacherReq) error {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	err := l.svcCtx.DBConn.Raw("INSERT INTO teacher (teacher_id, password,name,gender, age, title, phone) VALUES (?, ?, ?, ?, ?, ?, ?)", req.TeacherID, req.Password, req.Name, req.Gender, req.Age, req.Title, req.Phone).Scan(&teacher).Error
	if err != nil {
		return xerr.WithCode(xerr.ErrUnknown, "创建教师失败: "+err.Error())
	}
	return nil
}
