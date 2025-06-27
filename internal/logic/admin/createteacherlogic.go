package admin

import (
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
	// todo: add your logic here and delete this line

	return nil
}
