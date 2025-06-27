package admin

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCourseAllStudentScoreLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取某学年某个相同课程名的课程的所有学生成绩总览
func NewGetCourseAllStudentScoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCourseAllStudentScoreLogic {
	return &GetCourseAllStudentScoreLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCourseAllStudentScoreLogic) GetCourseAllStudentScore(req *types.GetCourseAllStudentScoreReq) (resp *types.GetCourseAllStudentScoreResp, err error) {
	// todo: add your logic here and delete this line

	return
}
