package admin

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCourseScoreDistributionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取课程分数分布接口
func NewGetCourseScoreDistributionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCourseScoreDistributionLogic {
	return &GetCourseScoreDistributionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCourseScoreDistributionLogic) GetCourseScoreDistribution(req *types.GetCourseScoreDistributionReq) (resp *types.GetCourseScoreDistributionResp, err error) {
	// todo: add your logic here and delete this line

	return
}
