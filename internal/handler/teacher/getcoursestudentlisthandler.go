package teacher

import (
	"StudentManagement/internal/response"
	"net/http"

	"StudentManagement/internal/logic/teacher"
	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取教师所授课程下的学生列表
func GetCourseStudentListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetCourseStudentListReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := teacher.NewGetCourseStudentListLogic(r.Context(), svcCtx)
		resp, err := l.GetCourseStudentList(&req)
		response.HttpResponse(r, w, resp, err)
	}
}
