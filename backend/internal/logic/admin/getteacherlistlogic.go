package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTeacherListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取教师列表接口
func NewGetTeacherListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTeacherListLogic {
	return &GetTeacherListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTeacherListLogic) GetTeacherList(req *types.GetTeacherListReq) (resp *types.GetTeacherListResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var teachers []model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher").Scan(&teachers)
	teacherList := make([]types.TeacherListItem, 0, len(teachers))
	for _, t := range teachers {
		teacherList = append(teacherList, types.TeacherListItem{
			ID:        t.ID,
			TeacherID: t.TeacherID,
			Name:      t.Name,
			Gender:    t.Gender,
			Age:       t.Age,
			Title:     t.Title,
			Phone:     t.Phone,
			IsAdmin:   t.IsAdmin,
		})
	}
	return &types.GetTeacherListResp{
		List: teacherList,
	}, nil
}
