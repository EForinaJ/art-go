package system

import (
	"context"

	v1 "server/api/system/v1"
	"server/internal/consts"
	"server/internal/service"

	"github.com/gogf/gf/v2/util/gconv"
)

func (c *ControllerV1) GetOrderInstructions(ctx context.Context, req *v1.GetOrderInstructionsReq) (res *v1.GetOrderInstructionsRes, err error) {
	options, err := service.System().GetOne(ctx, consts.OrderInstructions)
	if err != nil {
		return nil, err
	}
	res = &v1.GetOrderInstructionsRes{
		Content: gconv.String(options),
	}
	return
}
