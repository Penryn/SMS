package student

import (
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetStudentScoreLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取学生课程成绩接口
func NewGetStudentScoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetStudentScoreLogic {
	return &GetStudentScoreLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type ScoreList struct {
	CourseID       int64   `json:"course_id"`
	CourseName     string  `json:"course_name"`
	Credit         float64 `json:"credit"`
	Score          float64 `json:"score"`
	RetakeRequired bool    `json:"retake_required"`
}

func (l *GetStudentScoreLogic) GetStudentScore(req *types.GetStudentScoreReq) (resp *types.GetStudentScoreResp, err error) {
	var scores []ScoreList
	l.svcCtx.DBConn.Raw("SELECT * FROM select_student_scores_and_retake_status(?,?)", req.ID, req.Year).Scan(&scores)
	scoreList := make([]types.ScoreList, len(scores))
	for i, score := range scores {
		scoreList[i] = types.ScoreList{
			CourseID:       score.CourseID,
			CourseName:     score.CourseName,
			Credits:        score.Credit,
			Score:          score.Score,
			RetakeRequired: score.RetakeRequired,
		}
	}
	resp = &types.GetStudentScoreResp{
		Scores: scoreList,
	}
	return
}
