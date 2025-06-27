package admin

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTeacherLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取教师信息接口
func NewGetTeacherLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTeacherLogic {
	return &GetTeacherLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTeacherLogic) GetTeacher(req *types.GetTeacherByAdminReq) (resp *types.GetTeacherByAdminResp, err error) {
	// todo: add your logic here and delete this line

	return
}
