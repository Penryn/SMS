package admin

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateTeachingLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新授课接口
func NewUpdateTeachingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateTeachingLogic {
	return &UpdateTeachingLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateTeachingLogic) UpdateTeaching(req *types.UpdateTeachingReq) error {
	// todo: add your logic here and delete this line

	return nil
}
