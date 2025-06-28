package teacher

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCourseStudentListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取教师所授课程下的学生列表
func NewGetCourseStudentListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCourseStudentListLogic {
	return &GetCourseStudentListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCourseStudentListLogic) GetCourseStudentList(req *types.GetCourseStudentListReq) (resp *types.GetCourseStudentListResp, err error) {
	// todo: add your logic here and delete this line

	return
}
