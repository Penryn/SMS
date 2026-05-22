package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCourseAllStudentScoreLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取某学年某个相同课程名的课程的所有学生成绩总览
func NewGetCourseAllStudentScoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCourseAllStudentScoreLogic {
	return &GetCourseAllStudentScoreLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type CourseScore struct {
	StudentID   int64   `db:"student_id"`
	StudentName string  `db:"student_name"`
	CourseName  string  `db:"course_name"`
	ClassName   string  `db:"class_name"`
	Semester    string  `db:"semester"`
	TeacherName string  `db:"teacher_name"`
	Score       float64 `db:"score"`
}

func (l *GetCourseAllStudentScoreLogic) GetCourseAllStudentScore(req *types.GetCourseAllStudentScoreReq) (resp *types.GetCourseAllStudentScoreResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var courseScores []CourseScore
	err = l.svcCtx.DBConn.Raw(`SELECT * FROM select_course_scores_by_name_and_year(?,?)`, req.CourseName, req.SchoolYear).Scan(&courseScores).Error
	if err != nil {
		logx.Error("Failed to get course scores:", err)
		return nil, xerr.WithCode(xerr.ErrUnknown, "查询课程成绩失败")
	}
	courseScoreList := make([]types.StudentScoreItem, len(courseScores))
	for i, score := range courseScores {
		courseScoreList[i] = types.StudentScoreItem{
			StudentID:   score.StudentID,
			StudentName: score.StudentName,
			CourseName:  score.CourseName,
			ClassName:   score.ClassName,
			Semester:    score.Semester,
			TeacherName: score.TeacherName,
			Score:       score.Score,
		}
	}
	resp = &types.GetCourseAllStudentScoreResp{
		Scores: courseScoreList,
	}
	return
}
