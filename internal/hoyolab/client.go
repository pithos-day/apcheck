// Package hoyolab は HoYoLAB の非公開 API を呼ぶ HTTP クライアント。
package hoyolab

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"time"
)

// 既定のエンドポイント。テストでは Client のフィールドを httptest のサーバーに差し替える。
const (
	DefaultBBSBase = "https://bbs-api-os.hoyolab.com"
	DefaultZZZBase = "https://sg-act-nap-api.hoyolab.com"
)

// Client は Cookie を付けて HoYoLAB の API を呼ぶ。
type Client struct {
	HTTP    *http.Client
	Cookie  string
	BBSBase string
	ZZZBase string
	Lang    string // x-rpc-language。エラーメッセージの言語に効く

	now func() time.Time
	rng *rand.Rand
}

// NewClient は既定のエンドポイントとタイムアウトで Client を作る。
func NewClient(cookie string) *Client {
	return &Client{
		// Waybar から 60 秒ごとに呼ばれるので、応答しないサーバーで詰まらないよう短めにする。
		HTTP:    &http.Client{Timeout: 10 * time.Second},
		Cookie:  cookie,
		BBSBase: DefaultBBSBase,
		ZZZBase: DefaultZZZBase,
		Lang:    "ja-jp",
		now:     time.Now,
		rng:     rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())),
	}
}

// envelope は HoYoLAB の API が共通で返す外側の JSON。
// エラーでも HTTP 200 で返り、retcode が 0 以外になる。
type envelope struct {
	Retcode int             `json:"retcode"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// APIError は retcode が 0 以外だったことを表す。
type APIError struct {
	Retcode int
	Message string
	URL     string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("hoyolab: retcode %d: %s", e.Retcode, e.Message)
}

// IsAuthError は err が Cookie の不備（未ログイン・期限切れ）によるものかを返す。
func IsAuthError(err error) bool {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	_, ok := authRetcodes[apiErr.Retcode]
	return ok
}

// authRetcodes は Cookie が無効なときに返る retcode。
var authRetcodes = map[int]struct{}{
	-100:  {}, // 未ログイン。Cookie が空でも不正な値でもこれが返る
	10001: {}, // 認証エラー（Cookie の期限切れ、DS の不一致など）
}

// Get は url を GET し、data を v にデコードする。
func (c *Client) Get(ctx context.Context, url string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("DS", dynamicSecret(c.now(), c.rng))
	req.Header.Set("x-rpc-app_version", "1.5.0")
	req.Header.Set("x-rpc-client_type", "5")
	req.Header.Set("x-rpc-language", c.Lang)
	req.Header.Set("Cookie", c.Cookie)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("hoyolab: %s: HTTP %s", url, resp.Status)
	}

	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		return fmt.Errorf("hoyolab: %s: %w", url, err)
	}
	if env.Retcode != 0 {
		return &APIError{Retcode: env.Retcode, Message: env.Message, URL: url}
	}
	if v == nil {
		return nil
	}
	if err := json.Unmarshal(env.Data, v); err != nil {
		return fmt.Errorf("hoyolab: %s: decode data: %w", url, err)
	}
	return nil
}
