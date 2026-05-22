package admin

import (
	"StudentManagement/internal/response"
	"net/http"

	"StudentManagement/internal/logic/admin"
	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 各生源地招收学生数量
func GetCityStudentCountHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetCityStudentCountReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := admin.NewGetCityStudentCountLogic(r.Context(), svcCtx)
		resp, err := l.GetCityStudentCount(&req)
		response.HttpResponse(r, w, resp, err)
	}
}
