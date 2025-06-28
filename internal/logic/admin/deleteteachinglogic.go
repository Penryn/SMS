package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteTeachingLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除授课接口
func NewDeleteTeachingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteTeachingLogic {
	return &DeleteTeachingLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteTeachingLogic) DeleteTeaching(req *types.DeleteTeachingReq) error {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var teaching model.Teaching
	l.svcCtx.DBConn.Raw("DELETE FROM teaching WHERE id = ?", req.ID).Scan(&teaching)

	return nil
}
