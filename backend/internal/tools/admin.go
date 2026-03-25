package tools

//func WriteResp(w http.ResponseWriter, r *http.Request, resp *types.AdminResp) {
//	if resp == nil {
//		resp = &types.AdminResp{Code: 10000, Message: "Successful", Data: map[string]any{}}
//	}
//	if resp.Code == 0 {
//		resp.Code = 10000
//	}
//	if resp.Message == "" {
//		resp.Message = "Successful"
//	}
//	httpx.OkJsonCtx(r.Context(), w, resp)
//}
//
//func WriteErr(w http.ResponseWriter, r *http.Request, err error) {
//	msg := "Internal Error"
//	if err != nil {
//		msg = err.Error()
//	}
//	httpx.OkJsonCtx(r.Context(), w, &types.AdminResp{Code: 10005, Message: msg, Data: nil})
//}
