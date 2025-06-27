package student

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetClassCourseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取班级课程列表接口
func NewGetClassCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetClassCourseLogic {
	return &GetClassCourseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetClassCourseLogic) GetClassCourse(req *types.GetClassCourseReq) (resp *types.GetCourseResp, err error) {
	// todo: add your logic here and delete this line

	return
}
