package admin

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCityGpaTopTenCountLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取各生源地在各专业绩点前十的数量
func NewGetCityGpaTopTenCountLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCityGpaTopTenCountLogic {
	return &GetCityGpaTopTenCountLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCityGpaTopTenCountLogic) GetCityGpaTopTenCount(req *types.GetCityGpaTopTenCountReq) (resp *types.GetCityGpaTopTenCountResp, err error) {
	// todo: add your logic here and delete this line

	return
}
