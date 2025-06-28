package student

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetStudentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取学生信息接口
func NewGetStudentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetStudentLogic {
	return &GetStudentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetStudentLogic) GetStudent(req *types.GetStudentReq) (resp *types.GetStudentResp, err error) {
	var student model.Student
	l.svcCtx.DBConn.Raw("SELECT * FROM student WHERE id = ?", req.ID).Scan(&student)
	if student == (model.Student{}) {
		return nil, xerr.WithCode(xerr.ErrUserNotFound, "用户不存在")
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
	resp = &types.GetStudentResp{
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
