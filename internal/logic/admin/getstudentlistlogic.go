package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetStudentListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取学生列表接口
func NewGetStudentListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetStudentListLogic {
	return &GetStudentListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetStudentListLogic) GetStudentList(req *types.GetStudentListReq) (resp *types.GetStudentListResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var students []model.Student
	l.svcCtx.DBConn.Raw("SELECT * FROM student WHERE class_id = ?", req.ClassID).Scan(&students)
	studentList := make([]types.StudentListItem, 0, len(students))
	for _, student := range students {
		studentList = append(studentList, types.StudentListItem{
			ID:        student.ID,
			StudentID: student.StudentID,
			Gender:    student.Gender,
			Name:      student.Name,
			Age:       student.Age,
			ClassID:   student.ClassID,
			CityID:    student.CityID,
		})
	}
	resp = &types.GetStudentListResp{
		List: studentList,
	}
	return
}
