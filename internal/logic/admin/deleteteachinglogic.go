package admin

import (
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
	// todo: add your logic here and delete this line

	return nil
}
