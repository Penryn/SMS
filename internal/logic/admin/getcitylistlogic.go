package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCityListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取城市列表接口
func NewGetCityListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCityListLogic {
	return &GetCityListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCityListLogic) GetCityList(req *types.GetCityListReq) (resp *types.GetCityListResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var cityList []model.City
	l.svcCtx.DBConn.Raw("SELECT * FROM city WHERE province_id = ?", req.ProvinceID).Scan(&cityList)
	cities := make([]types.CityItem, 0, len(cityList))
	for _, city := range cityList {
		cities = append(cities, types.CityItem{
			ID:         city.ID,
			Name:       city.Name,
			ProvinceID: city.ProvinceID,
		})
	}
	resp = &types.GetCityListResp{
		Cities: cities,
	}
	return
}
