package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetAvgScoreLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取每门课程平均成绩接口
func NewGetAvgScoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAvgScoreLogic {
	return &GetAvgScoreLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 课程平均成绩视图对应的结构体
type CourseAvgScoreView struct {
	CourseID   int64   `gorm:"column:course_id"`
	CourseName string  `gorm:"column:course_name"`
	SchoolYear int64   `gorm:"column:school_year"`
	AvgScore   float64 `gorm:"column:avg_score"`
}

func (l *GetAvgScoreLogic) GetAvgScore(req *types.GetAvgScoreReq) (resp *types.GetAvgScoreResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var avgScores []CourseAvgScoreView
	err = l.svcCtx.DBConn.Raw("SELECT * FROM course_avg_score_view").Scan(&avgScores).Error
	if err != nil {
		l.Logger.Error("获取课程平均成绩失败:", err)
		return nil, xerr.WithCode(xerr.ErrUnknown, "获取课程平均成绩失败")
	}
	avgScoreList := make([]types.GetAvgScoreItem, len(avgScores))
	for i, avgScore := range avgScores {
		avgScoreList[i] = types.GetAvgScoreItem{
			CourseID:   avgScore.CourseID,
			CourseName: avgScore.CourseName,
			SchoolYear: avgScore.SchoolYear,
			AvgScore:   avgScore.AvgScore,
		}
	}
	resp = &types.GetAvgScoreResp{
		AvgScores: avgScoreList,
	}
	return
}
