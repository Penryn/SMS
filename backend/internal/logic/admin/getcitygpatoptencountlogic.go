package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCityGpaTopTenCountLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取各生源地在各专业绩点前十的数量
func NewGetCityGpaTopTenCountLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCityGpaTopTenCountLogic {
	return &GetCityGpaTopTenCountLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type Top10GpaByProvinceDepartmentView struct {
	ProvinceName   string `gorm:"column:province_name"`
	DepartmentName string `gorm:"column:department_name"`
	Top10Count     int64  `gorm:"column:top10_count"`
}

func (l *GetCityGpaTopTenCountLogic) GetCityGpaTopTenCount(req *types.GetCityGpaTopTenCountReq) (resp *types.GetCityGpaTopTenCountResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var top10Counts []Top10GpaByProvinceDepartmentView
	err = l.svcCtx.DBConn.Raw("SELECT * FROM top10_gpa_by_province_department_view").Scan(&top10Counts).Error
	top10CountList := make([]types.GetCityGpaTopTenCountItem, 0)
	for _, count := range top10Counts {
		top10CountList = append(top10CountList, types.GetCityGpaTopTenCountItem{
			ProvinceName:   count.ProvinceName,
			DepartmentName: count.DepartmentName,
			TopTenCount:    count.Top10Count,
		})
	}
	resp = &types.GetCityGpaTopTenCountResp{
		List: top10CountList,
	}
	return
}
