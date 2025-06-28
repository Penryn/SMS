package teacher

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCourseAvgScoreLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取教师所授课程平均成绩
func NewGetCourseAvgScoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCourseAvgScoreLogic {
	return &GetCourseAvgScoreLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type TeacherCourseAvgScore struct {
	TeacherID  string  `json:"teacher_id"`  // 教师工号
	CourseName string  `json:"course_name"` // 课程名
	ClassName  string  `json:"class_name"`  // 班级名
	SchoolYear int64   `json:"school_year"` // 学年
	AvgScore   float64 `json:"avg_score"`   // 平均成绩
}

func (l *GetCourseAvgScoreLogic) GetCourseAvgScore(req *types.GetCourseAvgScoreReq) (resp *types.GetTeacherCourseAvgScoreResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.TeacherID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	var avgScores []TeacherCourseAvgScore
	l.svcCtx.DBConn.Raw("SELECT * FROM select_teacher_course_avg_scores(?)", teacher.ID).Scan(&avgScores)
	avgScoreList := make([]types.GetTeacherCourseAvgScoreItem, len(avgScores))
	for i, avgScore := range avgScores {
		avgScoreList[i] = types.GetTeacherCourseAvgScoreItem{
			CourseName: avgScore.CourseName,
			ClassName:  avgScore.ClassName,
			SchoolYear: avgScore.SchoolYear,
			AvgScore:   avgScore.AvgScore,
		}
	}
	resp = &types.GetTeacherCourseAvgScoreResp{
		AvgScores: avgScoreList,
	}
	return
}
