package utils

import "cost/kitex_gen/cost/base"

// return success base resp
func GetSuccessBaseResp() *base.BaseResp {
	return &base.BaseResp{
		Code: "200",
		Msg:  "suucess",
	}
}
