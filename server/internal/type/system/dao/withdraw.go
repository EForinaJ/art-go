package dao_system

type Withdraw struct {
	MinWithdraw     float64 `json:"minWithdraw" dc:"最小提现金额，表示允许的最小提现数额"`
	WithDrawPercent int     `json:"withDrawPercent" dc:"提现百分比，表示提现时的手续费比例"`
}
