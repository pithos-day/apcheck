package hoyolab

import (
	"context"
	"errors"
	"net/url"
)

// Role は HoYoLAB アカウントに紐づいたゲームのキャラクター（ロール）。
type Role struct {
	GameID   int    `json:"game_id"`
	GameName string `json:"game_name"`
	RoleID   string `json:"game_role_id"`
	Region   string `json:"region"`
	Nickname string `json:"nickname"`
	Level    int    `json:"level"`
}

// AccountUID は Cookie の持ち主の HoYoLAB の UID を返す。Cookie が有効かの確認にも使う。
func (c *Client) AccountUID(ctx context.Context) (string, error) {
	var data struct {
		UserInfo struct {
			UID string `json:"uid"`
		} `json:"user_info"`
	}
	if err := c.Get(ctx, c.BBSBase+"/community/user/wapi/getUserFullInfo", &data); err != nil {
		return "", err
	}
	if data.UserInfo.UID == "" {
		return "", errors.New("hoyolab: getUserFullInfo: uid is empty")
	}
	return data.UserInfo.UID, nil
}

// Roles は uid のアカウントに紐づいた全ゲームのロールを返す。
func (c *Client) Roles(ctx context.Context, uid string) ([]Role, error) {
	var data struct {
		List []Role `json:"list"`
	}
	u := c.BBSBase + "/game_record/card/wapi/getGameRecordCard?uid=" + url.QueryEscape(uid)
	if err := c.Get(ctx, u, &data); err != nil {
		return nil, err
	}
	return data.List, nil
}
