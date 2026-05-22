package teacher

import (
	"StudentManagement/internal/response"
	"net/http"

	"StudentManagement/internal/logic/teacher"
	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取教师信息
func GetTeacherHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetTeacherReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := teacher.NewGetTeacherLogic(r.Context(), svcCtx)
		resp, err := l.GetTeacher(&req)
		response.HttpResponse(r, w, resp, err)
	}
}
