package oauth

import (
	"fmt"
	"github.com/wjp-letgo/letgo/lib"
	tiktokConfig "github.com/wjp-letgo/tiktok-go/config"
	oauthentity "github.com/wjp-letgo/tiktok-go/oauth/entity"
)

//OAuth
type OAuth struct {
	Config *tiktokConfig.Config
}

//AuthorizationURL
func (a *OAuth) AuthorizationURL(state string) string {
	return fmt.Sprintf("%s/oauth/authorize?app_key=%s&state=%s", a.Config.BaseURL, a.Config.AppKey, state)
}

//GetAccessToken 获得token（官方：GET /api/v2/token/get）
func (a *OAuth) GetAccessToken(code string) *oauthentity.GetAccessTokenResult {
	var result oauthentity.GetAccessTokenResult
	params := lib.InRow{
		"app_key":    a.Config.AppKey,
		"app_secret": a.Config.AppSecret,
		"auth_code":  code,
		"grant_type": "authorized_code",
	}
	err := a.Config.HttpAuthGet("/api/v2/token/get", params, &result)
	if err != nil {
		result.Code = -1
		result.Message = err.Error()
	}
	return &result
}

//RefreshToken 刷新token（官方：GET /api/v2/token/refresh）
func (a *OAuth) RefreshToken(refreshToken string) *oauthentity.GetAccessTokenResult {
	var result oauthentity.GetAccessTokenResult
	params := lib.InRow{
		"app_key":       a.Config.AppKey,
		"app_secret":    a.Config.AppSecret,
		"refresh_token": refreshToken,
		"grant_type":    "refresh_token",
	}
	err := a.Config.HttpAuthGet("/api/v2/token/refresh", params, &result)
	if err != nil {
		result.Code = -1
		result.Message = err.Error()
	}
	return &result
}
