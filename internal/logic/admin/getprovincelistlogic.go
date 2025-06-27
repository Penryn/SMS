package admin

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetProvinceListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取省份列表接口
func NewGetProvinceListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProvinceListLogic {
	return &GetProvinceListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetProvinceListLogic) GetProvinceList(req *types.GetProvinceListReq) (resp *types.GetProvinceListResp, err error) {
	// todo: add your logic here and delete this line

	return
}
