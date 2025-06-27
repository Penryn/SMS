package student

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTeacherCourseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取教师课程列表接口
func NewGetTeacherCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTeacherCourseLogic {
	return &GetTeacherCourseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTeacherCourseLogic) GetTeacherCourse(req *types.GetTeacherCourseReq) (resp *types.GetCourseResp, err error) {
	// todo: add your logic here and delete this line

	return
}
