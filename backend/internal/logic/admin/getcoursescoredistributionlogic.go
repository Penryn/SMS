package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCourseScoreDistributionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取课程分数分布接口
func NewGetCourseScoreDistributionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCourseScoreDistributionLogic {
	return &GetCourseScoreDistributionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type CourseScoreDistributionItem struct {
	ScoreRange string `json:"score_range"`
	Count      int64  `json:"count"`
}

func (l *GetCourseScoreDistributionLogic) GetCourseScoreDistribution(req *types.GetCourseScoreDistributionReq) (resp *types.GetCourseScoreDistributionResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var courseDistributions []CourseScoreDistributionItem
	err = l.svcCtx.DBConn.Raw("SELECT * FROM select_course_score_distribution(?, ?)", req.CourseID, req.SchoolYear).Scan(&courseDistributions).Error
	if err != nil {
		return nil, xerr.WithCode(xerr.ErrUnknown, "查询课程分数分布失败")
	}
	courseDistributionList := make([]types.ScoreDistributionItem, len(courseDistributions))
	for i, distribution := range courseDistributions {
		courseDistributionList[i] = types.ScoreDistributionItem{
			ScoreRange: distribution.ScoreRange,
			Count:      distribution.Count,
		}
	}
	resp = &types.GetCourseScoreDistributionResp{
		Distribution: courseDistributionList,
	}
	return
}
