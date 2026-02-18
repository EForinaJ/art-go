package router

import (
	"server/internal/controller/account"
	"server/internal/controller/auth"
	"server/internal/controller/manage"
	"server/internal/controller/menu"
	"server/internal/controller/permission"
	"server/internal/controller/role"
	"server/internal/controller/site"
	"server/internal/controller/system"
	"server/internal/controller/upload"
	"server/internal/controller/user"
	"server/internal/middleware"

	"github.com/gogf/gf/v2/net/ghttp"
)

func LoadRouter(s *ghttp.Server) {
	s.Group("/api/v1/admin", func(group *ghttp.RouterGroup) {
		group.Middleware(ghttp.MiddlewareHandlerResponse)
		group.Bind(
			auth.NewV1(),
			site.NewV1(),
		).Middleware(middleware.Response)
		group.Bind(
			account.NewV1(),
		).Middleware(middleware.Auth).Middleware(middleware.Response)
		group.Middleware(middleware.Auth)
		group.Middleware(middleware.Casbin)
		group.Middleware(middleware.Response)
		group.Bind(
			upload.NewV1(),
			menu.NewV1(),
			permission.NewV1(),
			role.NewV1(),
			manage.NewV1(),
			user.NewV1(),
			system.NewV1(),
		)
	})
}
