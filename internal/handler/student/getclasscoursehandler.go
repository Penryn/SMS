package student

import (
	"StudentManagement/internal/response"
	"net/http"

	"StudentManagement/internal/logic/student"
	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取班级课程列表接口
func GetClassCourseHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetClassCourseReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := student.NewGetClassCourseLogic(r.Context(), svcCtx)
		resp, err := l.GetClassCourse(&req)
		response.HttpResponse(r, w, resp, err)
	}
}
