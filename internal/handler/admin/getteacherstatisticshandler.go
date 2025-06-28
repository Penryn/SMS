package admin

import (
	"StudentManagement/internal/response"
	"net/http"

	"StudentManagement/internal/logic/admin"
	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取教师授课统计
func GetTeacherStatisticsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetTeacherStatisticsReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := admin.NewGetTeacherStatisticsLogic(r.Context(), svcCtx)
		resp, err := l.GetTeacherStatistics(&req)
		response.HttpResponse(r, w, resp, err)
	}
}
