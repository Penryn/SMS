package student

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetStudentScoreLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取学生课程成绩接口
func NewGetStudentScoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetStudentScoreLogic {
	return &GetStudentScoreLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetStudentScoreLogic) GetStudentScore(req *types.GetStudentScoreReq) (resp *types.GetStudentScoreResp, err error) {
	// todo: add your logic here and delete this line

	return
}
