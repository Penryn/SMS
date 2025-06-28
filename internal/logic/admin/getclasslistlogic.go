package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetClassListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取班级列表接口
func NewGetClassListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetClassListLogic {
	return &GetClassListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetClassListLogic) GetClassList(req *types.GetClassListReq) (resp *types.GetClassListResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var classList []model.Class
	l.svcCtx.DBConn.Raw("SELECT * FROM class WHERE department_id = ?", req.DepartmentID).Scan(&classList)
	classes := make([]types.ClassListItem, 0, len(classList))
	for _, class := range classList {
		classes = append(classes, types.ClassListItem{
			ID:           class.ID,
			Name:         class.Name,
			DepartmentID: class.DepartmentID,
		})
	}
	resp = &types.GetClassListResp{
		List: classes,
	}
	return
}
