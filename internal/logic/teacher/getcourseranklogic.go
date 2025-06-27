package teacher

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCourseRankLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取教师所授课程成绩排名
func NewGetCourseRankLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCourseRankLogic {
	return &GetCourseRankLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCourseRankLogic) GetCourseRank(req *types.GetCourseRankReq) (resp *types.GetCourseRankResp, err error) {
	// todo: add your logic here and delete this line

	return
}
