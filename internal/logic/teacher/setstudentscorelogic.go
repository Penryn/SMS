package teacher

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetStudentScoreLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 设置学生成绩
func NewSetStudentScoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetStudentScoreLogic {
	return &SetStudentScoreLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SetStudentScoreLogic) SetStudentScore(req *types.SetStudentScoreReq) error {
	// todo: add your logic here and delete this line

	return nil
}
