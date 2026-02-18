package dao_system

type WechatMiniProgram struct {
	IsReview int    `json:"isReview" dc:"微信小程序审核模式"`
	Appid    string `json:"appId" dc:"微信小程序AppID"`
	Secret   string `json:"secret" dc:"微信小程序Secret"`
}
