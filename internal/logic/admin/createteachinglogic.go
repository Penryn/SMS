package admin

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateTeachingLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建授课接口
func NewCreateTeachingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateTeachingLogic {
	return &CreateTeachingLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateTeachingLogic) CreateTeaching(req *types.CreateTeachingReq) error {
	// todo: add your logic here and delete this line

	return nil
}
