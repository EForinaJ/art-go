package system

import (
	"context"

	v1 "server/api/system/v1"
	"server/internal/consts"
	"server/internal/service"
)

func (c *ControllerV1) SaveOrderInstructions(ctx context.Context, req *v1.SaveOrderInstructionsReq) (res *v1.SaveOrderInstructionsRes, err error) {
	err = service.System().SaveConfig(ctx, consts.OrderInstructions, "下单须知", req.Content)
	return
}
