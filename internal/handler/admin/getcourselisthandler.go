package admin

import (
	"StudentManagement/internal/response"
	"net/http"

	"StudentManagement/internal/logic/admin"
	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取课程列表接口
func GetCourseListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetCourseListReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := admin.NewGetCourseListLogic(r.Context(), svcCtx)
		resp, err := l.GetCourseList(&req)
		response.HttpResponse(r, w, resp, err)
	}
}
