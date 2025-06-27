package admin

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTeachingListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取授课列表接口
func NewGetTeachingListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTeachingListLogic {
	return &GetTeachingListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTeachingListLogic) GetTeachingList(req *types.GetTeachingListReq) (resp *types.GetTeachingListResp, err error) {
	// todo: add your logic here and delete this line

	return
}
