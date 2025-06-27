package admin

import (
	"net/http"

	"StudentManagement/internal/logic/admin"
	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取学生列表接口
func GetStudentListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetStudentListReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := admin.NewGetStudentListLogic(r.Context(), svcCtx)
		resp, err := l.GetStudentList(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
