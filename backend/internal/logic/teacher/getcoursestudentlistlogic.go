package teacher

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCourseStudentListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取教师所授课程下的学生列表
func NewGetCourseStudentListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCourseStudentListLogic {
	return &GetCourseStudentListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type CourseStudent struct {
	StudentId   int64   `json:"student_id"`
	StudentName string  `json:"student_name"`
	ClassName   string  `json:"class_name"`
	Score       float64 `json:"score"`
	Rank        int64   `json:"rank"`
}

func (l *GetCourseStudentListLogic) GetCourseStudentList(req *types.GetCourseStudentListReq) (resp *types.GetCourseStudentListResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE teacher.id = ?", req.TeacherID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	var students []CourseStudent
	l.svcCtx.DBConn.Raw("SELECT * FROM select_students_by_teacher_course(?,?)", teacher.TeacherID, req.CourseID).Scan(&students)
	var studentList []types.GetCourseStudentListItem
	for _, student := range students {
		studentList = append(studentList, types.GetCourseStudentListItem{
			StudentId:   student.StudentId,
			StudentName: student.StudentName,
			ClassName:   student.ClassName,
			Score:       student.Score,
			Rank:        student.Rank,
		})
	}
	resp = &types.GetCourseStudentListResp{
		Students: studentList,
	}
	return
}
