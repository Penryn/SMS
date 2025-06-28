package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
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

type ProvinceCityStudentCount struct {
	ProvinceID   int64  `json:"province_id" db:"province_id"`
	ProvinceName string `json:"province_name" db:"province_name"`
	CityID       int64  `json:"city_id" db:"city_id"`
	CityName     string `json:"city_name" db:"city_name"`
	StudentCount int64  `json:"student_count" db:"student_count"`
}

func (l *GetCityStudentCountLogic) GetCityStudentCount(req *types.GetCityStudentCountReq) (resp *types.GetCityStudentCountResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var counts []ProvinceCityStudentCount
	err = l.svcCtx.DBConn.Raw("SELECT * FROM province_city_student_count_view").Scan(&counts).Error
	if err != nil {
		l.Logger.Error("获取各生源地招收学生数量失败:", err)
		return nil, xerr.WithCode(xerr.ErrUnknown, "获取各生源地招收学生数量失败")
	}
	var countList []types.GetCityStudentCountItem
	for _, count := range counts {
		countList = append(countList, types.GetCityStudentCountItem{
			ProvinceID:   count.ProvinceID,
			ProvinceName: count.ProvinceName,
			CityID:       count.CityID,
			CityName:     count.CityName,
			StudentCount: count.StudentCount,
		})
	}
	resp = &types.GetCityStudentCountResp{
		List: countList,
	}
	return
}
