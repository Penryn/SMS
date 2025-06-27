package admin

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCityStudentCountLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 各生源地招收学生数量
func NewGetCityStudentCountLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCityStudentCountLogic {
	return &GetCityStudentCountLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCityStudentCountLogic) GetCityStudentCount(req *types.GetCityStudentCountReq) (resp *types.GetCityStudentCountResp, err error) {
	// todo: add your logic here and delete this line

	return
}
