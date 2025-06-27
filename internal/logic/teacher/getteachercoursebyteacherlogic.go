package teacher

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTeacherCourseByTeacherLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取教师所授课程
func NewGetTeacherCourseByTeacherLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTeacherCourseByTeacherLogic {
	return &GetTeacherCourseByTeacherLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTeacherCourseByTeacherLogic) GetTeacherCourseByTeacher(req *types.GetTeacherCourseByTeacherReq) (resp *types.GetCourseByTeacherResp, err error) {
	// todo: add your logic here and delete this line

	return
}
