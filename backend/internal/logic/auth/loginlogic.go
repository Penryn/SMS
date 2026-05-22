package auth

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"
	"StudentManagement/internal/xerr"
	"context"
	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 用户登录接口
func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginReq) (resp *types.LoginResp, err error) {
	if req.UserType == 1 {
		var student model.Student
		l.svcCtx.DBConn.Raw("SELECT * FROM student WHERE student_id = ?", req.Username).Scan(&student)
		if student == (model.Student{}) {
			return nil, xerr.WithCode(xerr.ErrUserNotFound, "用户不存在")
		} else if student.Password != req.Password {
			return nil, xerr.WithCode(xerr.ErrUserPasswordIncorrect, "用户密码错误")
		}
		resp = &types.LoginResp{
			UserType: 1,
			Id:       student.ID,
		}
	} else if req.UserType == 2 {
		var teacher model.Teacher
		l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE teacher_id = ?", req.Username).Scan(&teacher)
		if teacher == (model.Teacher{}) {
			return nil, xerr.WithCode(xerr.ErrUserNotFound, "用户不存在")
		} else if teacher.Password != req.Password {
			return nil, xerr.WithCode(xerr.ErrUserPasswordIncorrect, "用户密码错误")
		}
		resp = &types.LoginResp{
			UserType: 2,
			Id:       teacher.ID,
		}
	} else if req.UserType == 3 {
		var teacher model.Teacher
		l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE teacher_id = ?", req.Username).Scan(&teacher)
		if teacher == (model.Teacher{}) {
			return nil, xerr.WithCode(xerr.ErrUserNotFound, "用户不存在")
		} else if !teacher.IsAdmin {
			return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "用户权限不足")
		} else if teacher.Password != req.Password {
			return nil, xerr.WithCode(xerr.ErrUserPasswordIncorrect, "用户密码错误")
		}

		resp = &types.LoginResp{
			UserType: 3,
			Id:       teacher.ID,
		}
	}
	return
}
