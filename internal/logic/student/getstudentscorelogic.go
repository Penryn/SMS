package student

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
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
	var student model.Student
	l.svcCtx.DBConn.Raw("SELECT * FROM student WHERE student.id = ?", req.ID).Scan(&student)
	if student == (model.Student{}) {
		return nil, xerr.WithCode(xerr.ErrUserNotFound, "学生不存在")
	}
	var scores []ScoreList
	l.svcCtx.DBConn.Raw("SELECT * FROM select_student_scores_and_retake_status(?,?)", student.StudentID, req.Year).Scan(&scores)
	scoreList := make([]types.ScoreList, len(scores))
	for i, score := range scores {
		var course model.Course
		if err := l.svcCtx.DBConn.Raw("SELECT * FROM course WHERE course.id = ?", score.CourseID).Scan(&course).Error; err != nil {
			return nil, xerr.WithCode(xerr.ErrCourseNotFound, "课程不存在")
		}
		teachings := make([]model.Teaching, 0)
		l.svcCtx.DBConn.Raw("SELECT * FROM teaching WHERE course_id = ?", course.ID).Scan(&teachings)
		teachers := make([]types.TeacherList, len(teachings))
		for j, teaching := range teachings {
			var teacher model.Teacher
			l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE teacher.teacher_id = ?", teaching.TeacherID).Scan(&teacher)
			if teacher == (model.Teacher{}) {
				return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
			}
			teachers[j] = types.TeacherList{
				TeacherID:   teacher.ID,
				TeacherName: teacher.Name,
			}
		}
		scoreList[i] = types.ScoreList{
			CourseID:       score.CourseID,
			CourseName:     score.CourseName,
			SchoolYear:     course.SchoolYear,
			Semester:       course.Semester,
			Hours:          course.Hours,
			ExamType:       course.ExamType,
			TeacherList:    teachers,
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
