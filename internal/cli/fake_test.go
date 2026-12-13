package cli

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// fakeHoyolab は HoYoLAB の API を真似るテスト用サーバー。
type fakeHoyolab struct {
	srv      *httptest.Server
	calls    atomic.Int32 // 受けたリクエストの数
	retcode  atomic.Int32 // 0 以外なら全リクエストにこの retcode を返す
	hsrValue atomic.Int32 // HSR の current_stamina
}

const fakeCookie = "ltoken=tok; ltuid=1"

// newFakeHoyolab はサーバーを立て、apcheck の向き先をそこに変える。
func newFakeHoyolab(t *testing.T) *fakeHoyolab {
	t.Helper()
	f := &fakeHoyolab{}
	f.hsrValue.Store(250)
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	t.Setenv(envBBSBase, f.srv.URL)
	t.Setenv(envZZZBase, f.srv.URL)
	return f
}

func (f *fakeHoyolab) serve(w http.ResponseWriter, r *http.Request) {
	f.calls.Add(1)
	if rc := f.retcode.Load(); rc != 0 {
		fmt.Fprintf(w, `{"retcode":%d,"message":"error","data":null}`, rc)
		return
	}
	if !strings.Contains(r.Header.Get("Cookie"), "ltoken=tok") {
		fmt.Fprint(w, `{"retcode":-100,"message":"not logged in","data":null}`)
		return
	}
	var data string
	switch r.URL.Path {
	case "/community/user/wapi/getUserFullInfo":
		data = `{"user_info":{"uid":"42"}}`
	case "/game_record/card/wapi/getGameRecordCard":
		data = `{"list":[
			{"game_id":6,"game_name":"HSR","game_role_id":"800000001","region":"prod_official_asia","nickname":"Trailblazer","level":70},
			{"game_id":8,"game_name":"ZZZ","game_role_id":"1300000001","region":"prod_gf_jp","nickname":"Proxy","level":60},
			{"game_id":1,"game_name":"HI3","game_role_id":"1","region":"jp01","nickname":"Captain","level":88}
		]}`
	case "/game_record/hkrpg/api/note":
		v := f.hsrValue.Load()
		data = fmt.Sprintf(`{"current_stamina":%d,"max_stamina":300,"stamina_recover_time":%d}`, v, (300-v)*360)
	case "/event/game_record_zzz/api/zzz/note":
		data = `{"energy":{"progress":{"current":240,"max":240},"restore":0}}`
	default:
		http.NotFound(w, r)
		return
	}
	fmt.Fprintf(w, `{"retcode":0,"message":"OK","data":%s}`, data)
}
