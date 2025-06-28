package teacher

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetStudentByTeacherLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取教师所授课程下的学生信息
func NewGetStudentByTeacherLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetStudentByTeacherLogic {
	return &GetStudentByTeacherLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetStudentByTeacherLogic) GetStudentByTeacher(req *types.GetStudentByTeacherReq) (resp *types.GetStudentByTeacherResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.TeacherID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师信息不存在")
	}
	var student model.Student
	l.svcCtx.DBConn.Raw("SELECT * FROM student WHERE id = ?", req.StudentID).Scan(&student)
	if student == (model.Student{}) {
		return nil, xerr.WithCode(xerr.ErrUserNotFound, "学生信息不存在")
	}
	var class model.Class
	l.svcCtx.DBConn.Raw("SELECT * FROM class WHERE id = ?", student.ClassID).Scan(&class)
	if class == (model.Class{}) {
		return nil, xerr.WithCode(xerr.ErrClassNotFound, "班级不存在")
	}
	var city model.City
	l.svcCtx.DBConn.Raw("SELECT * FROM city WHERE id = ?", student.CityID).Scan(&city)
	if city == (model.City{}) {
		return nil, xerr.WithCode(xerr.ErrCityNotFound, "城市不存在")
	}
	resp = &types.GetStudentByTeacherResp{
		ID:           student.ID,
		StudentID:    student.StudentID,
		Name:         student.Name,
		Gender:       student.Gender,
		Age:          student.Age,
		ClassID:      student.ClassID,
		ClassName:    class.Name,
		GPA:          student.GPA,
		CityID:       student.CityID,
		CityName:     city.Name,
		TotalCredits: student.TotalCredits,
	}

	return
}
