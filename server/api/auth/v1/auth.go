package v1

import (
	dao_auth "server/internal/type/auth/dao"
	dto_auth "server/internal/type/auth/dto"

	"github.com/gogf/gf/v2/frame/g"
)

type LoginReq struct {
	g.Meta `path:"/login" method:"post" tags:"登录" summary:"登录接口"`
	*dto_auth.Login
}
type LoginRes struct {
	*dao_auth.Login
}
