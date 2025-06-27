package admin

import (
	"net/http"

	"StudentManagement/internal/logic/admin"
	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 删除班级接口
func DeleteClassHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DeleteClassReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := admin.NewDeleteClassLogic(r.Context(), svcCtx)
		err := l.DeleteClass(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.Ok(w)
		}
	}
}
