package student

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SelectCourseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 学生选课接口
func NewSelectCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SelectCourseLogic {
	return &SelectCourseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SelectCourseLogic) SelectCourse(req *types.SelectCourseReq) error {
	// todo: add your logic here and delete this line

	return nil
}
