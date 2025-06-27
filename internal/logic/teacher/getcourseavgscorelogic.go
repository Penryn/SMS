package teacher

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCourseAvgScoreLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取教师所授课程平均成绩
func NewGetCourseAvgScoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCourseAvgScoreLogic {
	return &GetCourseAvgScoreLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCourseAvgScoreLogic) GetCourseAvgScore(req *types.GetCourseAvgScoreReq) (resp *types.GetTeacherCourseAvgScoreResp, err error) {
	// todo: add your logic here and delete this line

	return
}
