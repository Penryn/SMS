package teacher

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetStudentByTeacherLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取教师所授课程下的学生信息
func NewGetStudentByTeacherLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetStudentByTeacherLogic {
	return &GetStudentByTeacherLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetStudentByTeacherLogic) GetStudentByTeacher(req *types.GetStudentByTeacherReq) (resp *types.GetStudentByTeacherResp, err error) {
	// todo: add your logic here and delete this line

	return
}
