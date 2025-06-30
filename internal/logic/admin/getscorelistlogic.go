package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetScoreListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取成绩列表接口
func NewGetScoreListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetScoreListLogic {
	return &GetScoreListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetScoreListLogic) GetScoreList(req *types.GetScoreListReq) (resp *types.GetScoreListResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var scores []model.Score
	l.svcCtx.DBConn.Raw("SELECT * FROM score").Scan(&scores)
	scoreList := make([]types.ScoreListItem, 0, len(scores))
	for _, score := range scores {
		scoreList = append(scoreList, types.ScoreListItem{
			ID:        score.ID,
			StudentID: score.StudentID,
			CourseID:  score.CourseID,
			Score:     score.Score,
		})
	}
	resp = &types.GetScoreListResp{
		List: scoreList,
	}
	return
}
