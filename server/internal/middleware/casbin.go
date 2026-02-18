package middleware

import (
	"server/internal/lib/casbin"
	"server/internal/utils/response"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/text/gstr"
)

// Casbin implements service.IMiddleware.
func Casbin(r *ghttp.Request) {

	obj := gstr.Replace(r.URL.Path, "/api/v1/admin", "")

	if r.GetCtxVar("userId").Int64() != 1 {
		if g.Cfg().MustGet(r.GetCtx(), "isDemo").Bool() && r.Method == "POST" {
			response.Error(r).SetCode(response.EXCEPTION).
				SetMessage("当前是演示站，请勿操作").Send()
		}
	}

	err := casbin.Enforcer.LoadPolicy()
	if err != nil {
		response.Error(r).SetCode(response.EXCEPTION).
			SetMessage("权限获取失败").Send()
	}

	sub := r.GetCtxVar("userId").String()

	ok, err := casbin.Enforcer.Enforce(sub, obj)
	if err != nil {
		response.Error(r).SetCode(response.EXCEPTION).
			SetMessage("权限获取失败").Send()
	}

	if ok {
		r.Middleware.Next()
	} else {
		response.Error(r).SetCode(response.EXCEPTION).
			SetMessage("您还没有权限").Send()
	}
}
