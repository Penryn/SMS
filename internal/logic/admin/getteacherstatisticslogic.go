package admin

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTeacherStatisticsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取教师授课统计
func NewGetTeacherStatisticsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTeacherStatisticsLogic {
	return &GetTeacherStatisticsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTeacherStatisticsLogic) GetTeacherStatistics(req *types.GetTeacherStatisticsReq) (resp *types.GetTeacherStatisticsResp, err error) {
	// todo: add your logic here and delete this line

	return
}
