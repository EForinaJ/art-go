package auth

import (
	"context"

	v1 "server/api/auth/v1"
	"server/internal/service"
)

func (c *ControllerV1) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	detail, err := service.Auth().Login(ctx, req.Login)
	if err != nil {
		return nil, err
	}
	res = &v1.LoginRes{
		Login: detail,
	}
	return
}
