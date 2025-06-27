package student

import (
	"net/http"

	"StudentManagement/internal/logic/student"
	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 修改学生信息接口
func UpdateStudentHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UpdateStudentReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := student.NewUpdateStudentLogic(r.Context(), svcCtx)
		err := l.UpdateStudent(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.Ok(w)
		}
	}
}
