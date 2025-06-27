package admin

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetClassCourseListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取班级的课程列表
func NewGetClassCourseListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetClassCourseListLogic {
	return &GetClassCourseListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetClassCourseListLogic) GetClassCourseList(req *types.GetClassCourseListReq) (resp *types.GetCourseListResp, err error) {
	// todo: add your logic here and delete this line

	return
}
