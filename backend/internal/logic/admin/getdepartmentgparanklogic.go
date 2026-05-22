package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetDepartmentGpaRankLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取GPA排名接口
func NewGetDepartmentGpaRankLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDepartmentGpaRankLogic {
	return &GetDepartmentGpaRankLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type DepartmentGpaRanking struct {
	Rank        int64   `json:"rank"`
	StudentID   string  `json:"student_id"`
	StudentName string  `json:"student_name"`
	ClassID     int64   `json:"class_id"`
	ClassName   string  `json:"class_name"`
	GPA         float64 `json:"gpa"`
}

func (l *GetDepartmentGpaRankLogic) GetDepartmentGpaRank(req *types.GetGpaRankReq) (resp *types.GetGPARankResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var GPARankings []DepartmentGpaRanking
	if req.Type == 1 {
		err = l.svcCtx.DBConn.Raw("SELECT * FROM select_department_gpa_ranking(?)", req.ID).Scan(&GPARankings).Error
	} else {
		err = l.svcCtx.DBConn.Raw("SELECT * FROM select_class_gpa_ranking(?)", req.ID).Scan(&GPARankings).Error
	}
	GPARankList := make([]types.GPARankItem, len(GPARankings))
	for i, ranking := range GPARankings {
		GPARankList[i] = types.GPARankItem{
			Rank:        ranking.Rank,
			StudentID:   ranking.StudentID,
			StudentName: ranking.StudentName,
			ClassID:     ranking.ClassID,
			ClassName:   ranking.ClassName,
			GPA:         ranking.GPA,
		}
	}
	resp = &types.GetGPARankResp{
		Rank: GPARankList,
	}
	return
}
