package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTeacherStatisticsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取教师授课统计
func NewGetTeacherStatisticsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTeacherStatisticsLogic {
	return &GetTeacherStatisticsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type TeacherCourseView struct {
	TeacherID    int64   `db:"teacher_id"`
	TeacherName  string  `db:"teacher_name"`
	CourseID     int64   `db:"course_id"`
	CourseName   string  `db:"course_name"`
	SchoolYear   int64   `db:"school_year"`
	Semester     string  `db:"semester"`
	StudentCount int64   `db:"student_count"`
	AvgScore     float64 `db:"avg_score"`
}

func (l *GetTeacherStatisticsLogic) GetTeacherStatistics(req *types.GetTeacherStatisticsReq) (resp *types.GetTeacherStatisticsResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}

	var courseViews []TeacherCourseView
	err = l.svcCtx.DBConn.Raw("SELECT * FROM teacher_course_view").Scan(&courseViews).Error
	if err != nil {
		logx.Error("Failed to get teacher course list:", err)
		return nil, xerr.WithCode(xerr.ErrUnknown, "查询教师课程列表失败")
	}
	courseViewList := make([]types.GetTeacherStatisticsItem, len(courseViews))
	for i, view := range courseViews {
		courseViewList[i] = types.GetTeacherStatisticsItem{
			CourseID:     view.CourseID,
			CourseName:   view.CourseName,
			SchoolYear:   view.SchoolYear,
			Semester:     view.Semester,
			StudentCount: view.StudentCount,
			AvgScore:     view.AvgScore,
			TeacherID:    view.TeacherID,
			TeacherName:  view.TeacherName,
		}
	}
	resp = &types.GetTeacherStatisticsResp{
		List: courseViewList,
	}
	return
}
