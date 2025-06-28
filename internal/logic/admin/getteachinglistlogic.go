package admin

import (
	"StudentManagement/internal/model"
	"StudentManagement/internal/xerr"
	"context"

	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTeachingListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取授课列表接口
func NewGetTeachingListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTeachingListLogic {
	return &GetTeachingListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTeachingListLogic) GetTeachingList(req *types.GetTeachingListReq) (resp *types.GetTeachingListResp, err error) {
	var teacher model.Teacher
	l.svcCtx.DBConn.Raw("SELECT * FROM teacher WHERE id = ?", req.AdminID).Scan(&teacher)
	if teacher == (model.Teacher{}) {
		return nil, xerr.WithCode(xerr.ErrTeacherNotFound, "教师不存在")
	}
	if teacher.IsAdmin != true {
		return nil, xerr.WithCode(xerr.ErrUserPermissionDenied, "无权限操作")
	}
	var teachings []model.Teaching
	l.svcCtx.DBConn.Raw("SELECT * FROM teaching WHERE (? = 0 OR teacher_id = ?) AND (? = 0 OR course_id = ?)", req.TeacherID, req.TeacherID, req.CourseID, req.CourseID).Scan(&teachings)
	teachingList := make([]types.TeachingListItem, 0, len(teachings))
	for _, teaching := range teachings {
		teachingList = append(teachingList, types.TeachingListItem{
			ID:        teaching.ID,
			CourseID:  teaching.CourseID,
			TeacherID: teaching.TeacherID,
		})
	}
	resp = &types.GetTeachingListResp{
		List: teachingList,
	}
	return
}
