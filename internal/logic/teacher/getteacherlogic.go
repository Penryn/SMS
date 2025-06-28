package teacher

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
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

// 获取教师信息
func NewGetTeacherLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTeacherLogic {
	return &GetTeacherLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTeacherLogic) GetTeacher(req *types.GetTeacherReq) (resp *types.GetTeacherResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.ID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师信息不存在")
	}
	resp = &types.GetTeacherResp{
		ID:        teacher.ID,
		TeacherID: teacher.TeacherID,
		Name:      teacher.Name,
		Gender:    teacher.Gender,
		Age:       teacher.Age,
		Title:     teacher.Title,
		Phone:     teacher.Phone,
		IsAdmin:   teacher.IsAdmin,
	}

	return
}
