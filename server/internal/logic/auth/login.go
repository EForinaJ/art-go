package auth

import (
	"context"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/lib/jwt"
	"server/internal/model/entity"
	dao_auth "server/internal/type/auth/dao"
	dto_auth "server/internal/type/auth/dto"
	utils_error "server/internal/utils/error"
	utlis_lock "server/internal/utils/lock"
	"server/internal/utils/response"
	"strings"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

// Login implements [service.IAuth].
func (s *sAuth) Login(ctx context.Context, req *dto_auth.Login) (res *dao_auth.Login, err error) {
	obj, err := dao.SysManage.Ctx(ctx).Fields(
		dao.SysManage.Columns().Salt,
		dao.SysManage.Columns().Password,
		dao.SysManage.Columns().Id,
	).Where(dao.SysManage.Columns().Phone, req.Phone).One()

	if obj.IsEmpty() {
		return nil, utils_error.Err(response.NOT_FOUND, response.CodeMsg(response.NOT_FOUND))
	}
	var user entity.SysManage
	obj.Struct(&user)
	randPwd := consts.SYSTEMNAME + req.PassWord + user.Salt
	randPwd = gmd5.MustEncryptString(randPwd)
	g.Dump(user.Password, randPwd)
	if !strings.EqualFold(user.Password, randPwd) {
		// 设置密码错误次数
		errTimes, _ := utlis_lock.SetCount(ctx, consts.LoginCount+req.Phone,
			consts.LoginLock+req.Phone, 1800, 5)
		having := 5 - errTimes
		if having == 0 {
			_, err = g.Redis().Del(ctx, consts.LoginCount+req.Phone)
			if err != nil {
				return nil, utils_error.Err(response.CACHE_SAVE_ERROR, response.CodeMsg(response.CACHE_SAVE_ERROR))
			}
			return nil, utils_error.Err(response.LOGIN_ERROR, "账号已锁定，请30分钟后再试")
		} else {
			return nil, utils_error.Err(response.LOGIN_ERROR, "密码不正确"+",还有"+gconv.String(having)+"次之后账号将锁定")
		}
	}

	token, err := jwt.GenToken(user.Id, user.Name)
	if err != nil {
		return nil, utils_error.Err(response.LOGIN_ERROR, response.CodeMsg(response.LOGIN_ERROR))
	}
	detail := dao_auth.Login{
		Token: token,
	}
	return &detail, nil
}
