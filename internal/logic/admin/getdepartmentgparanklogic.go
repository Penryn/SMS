package admin

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetDepartmentGpaRankLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取GPA排名接口
func NewGetDepartmentGpaRankLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDepartmentGpaRankLogic {
	return &GetDepartmentGpaRankLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetDepartmentGpaRankLogic) GetDepartmentGpaRank(req *types.GetGpaRankReq) (resp *types.GetGPARankResp, err error) {
	// todo: add your logic here and delete this line

	return
}
