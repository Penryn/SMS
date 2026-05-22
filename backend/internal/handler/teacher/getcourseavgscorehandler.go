package teacher

import (
	"StudentManagement/internal/response"
	"net/http"

	"StudentManagement/internal/logic/teacher"
	"StudentManagement/internal/svc"
	"StudentManagement/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取教师所授课程平均成绩
func GetCourseAvgScoreHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetCourseAvgScoreReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := teacher.NewGetCourseAvgScoreLogic(r.Context(), svcCtx)
		resp, err := l.GetCourseAvgScore(&req)
		response.HttpResponse(r, w, resp, err)
	}
}
