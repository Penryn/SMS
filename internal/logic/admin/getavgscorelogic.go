package admin

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetAvgScoreLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取每门课程平均成绩接口
func NewGetAvgScoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAvgScoreLogic {
	return &GetAvgScoreLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetAvgScoreLogic) GetAvgScore(req *types.GetAvgScoreReq) (resp *types.GetAvgScoreResp, err error) {
	// todo: add your logic here and delete this line

	return
}
