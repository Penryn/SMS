package student

import (
	"net/http"

	"StudentManagement/internal/logic/student"
	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取学生课程成绩接口
func GetStudentScoreHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetStudentScoreReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := student.NewGetStudentScoreLogic(r.Context(), svcCtx)
		resp, err := l.GetStudentScore(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
