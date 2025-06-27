package admin

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCityListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取城市列表接口
func NewGetCityListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCityListLogic {
	return &GetCityListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCityListLogic) GetCityList(req *types.GetCityListReq) (resp *types.GetCityListResp, err error) {
	// todo: add your logic here and delete this line

	return
}
