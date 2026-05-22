package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTeachingLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取授课信息接口
func NewGetTeachingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTeachingLogic {
	return &GetTeachingLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTeachingLogic) GetTeaching(req *types.GetTeachingReq) (resp *types.GetTeachingResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var teaching model.Teaching
	l.svcCtx.DBConn.Raw("SELECT * FROM teaching WHERE id = ?", req.ID).Scan(&teaching)
	if teaching == (model.Teaching{}) {
		return nil, xerr.WithCode(xerr.ErrTeachingNotFound, "授课信息不存在")
	}
	resp = &types.GetTeachingResp{
		ID:        teaching.ID,
		CourseID:  teaching.CourseID,
		TeacherID: teaching.TeacherID,
	}
	return
}
