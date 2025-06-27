package admin

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTeacherCourseListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取教师教授的课程列表
func NewGetTeacherCourseListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTeacherCourseListLogic {
	return &GetTeacherCourseListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTeacherCourseListLogic) GetTeacherCourseList(req *types.GetTeacherCourseListReq) (resp *types.GetCourseListResp, err error) {
	// todo: add your logic here and delete this line

	return
}
