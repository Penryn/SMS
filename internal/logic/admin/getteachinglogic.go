package admin

import (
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
	// todo: add your logic here and delete this line

	return
}
