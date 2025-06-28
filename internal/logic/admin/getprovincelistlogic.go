package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetProvinceListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取省份列表接口
func NewGetProvinceListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProvinceListLogic {
	return &GetProvinceListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetProvinceListLogic) GetProvinceList(req *types.GetProvinceListReq) (resp *types.GetProvinceListResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var provinces []model.Province
	l.svcCtx.DBConn.Raw("SELECT * FROM province").Scan(&provinces)
	provinceList := make([]types.ProvinceItem, 0, len(provinces))
	for _, province := range provinces {
		provinceList = append(provinceList, types.ProvinceItem{
			ID:   province.ID,
			Name: province.Name,
		})
	}
	resp = &types.GetProvinceListResp{
		Provinces: provinceList,
	}
	return
}
