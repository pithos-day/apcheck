package hoyolab

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// newTestClient は handler を返すサーバーに向けた Client を作る。
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c := NewClient("ltuid_v2=1; ltoken_v2=dummy")
	c.BBSBase = srv.URL
	c.ZZZBase = srv.URL
	return c
}

func TestDynamicSecret(t *testing.T) {
	now := time.Unix(1700000000, 0)
	ds := dynamicSecret(now, rand.New(rand.NewPCG(1, 2)))

	parts := strings.Split(ds, ",")
	if len(parts) != 3 {
		t.Fatalf("ds = %q, want 3 comma-separated parts", ds)
	}
	if parts[0] != "1700000000" {
		t.Errorf("t = %q, want %q", parts[0], "1700000000")
	}
	if len(parts[1]) != 6 || strings.Trim(parts[1], dsAlphabet) != "" {
		t.Errorf("r = %q, want 6 chars of [a-z0-9]", parts[1])
	}
	sum := md5.Sum(fmt.Appendf(nil, "salt=%s&t=%s&r=%s", dsSalt, parts[0], parts[1]))
	if want := hex.EncodeToString(sum[:]); parts[2] != want {
		t.Errorf("hash = %q, want %q", parts[2], want)
	}
}

func TestGetSendsHeaders(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		for _, h := range []string{"DS", "x-rpc-app_version", "x-rpc-client_type", "Cookie"} {
			if r.Header.Get(h) == "" {
				t.Errorf("header %s is missing", h)
			}
		}
		fmt.Fprint(w, `{"retcode":0,"message":"OK","data":{"user_info":{"uid":"42"}}}`)
	})
	uid, err := c.AccountUID(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if uid != "42" {
		t.Errorf("uid = %q, want %q", uid, "42")
	}
}

func TestGetRetcode(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		wantAuth bool
	}{
		{"not logged in", `{"retcode":-100,"message":"not logged in","data":null}`, true},
		{"invalid cookie", `{"retcode":10001,"message":"invalid","data":null}`, true},
		{"too many requests", `{"retcode":10101,"message":"limit","data":null}`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprint(w, tt.body)
			})
			err := c.Get(context.Background(), c.BBSBase+"/x", nil)
			if err == nil {
				t.Fatal("err = nil, want an APIError")
			}
			if got := IsAuthError(err); got != tt.wantAuth {
				t.Errorf("IsAuthError = %v, want %v (err: %v)", got, tt.wantAuth, err)
			}
		})
	}
}

func TestGetHTTPError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "down", http.StatusBadGateway)
	})
	err := c.Get(context.Background(), c.BBSBase+"/x", nil)
	if err == nil {
		t.Fatal("err = nil, want an error")
	}
	if IsAuthError(err) {
		t.Errorf("IsAuthError = true for HTTP 502")
	}
}

func TestRoles(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("uid"); got != "42" {
			t.Errorf("uid = %q, want %q", got, "42")
		}
		fmt.Fprint(w, `{"retcode":0,"message":"OK","data":{"list":[
			{"game_id":6,"game_name":"HSR","game_role_id":"800000001","region":"prod_official_asia","nickname":"Trailblazer","level":70},
			{"game_id":8,"game_name":"ZZZ","game_role_id":"1300000001","region":"prod_gf_jp","nickname":"Proxy","level":60}
		]}}`)
	})
	roles, err := c.Roles(context.Background(), "42")
	if err != nil {
		t.Fatal(err)
	}
	if len(roles) != 2 {
		t.Fatalf("len(roles) = %d, want 2", len(roles))
	}
	if roles[0].GameID != 6 || roles[0].RoleID != "800000001" || roles[0].Region != "prod_official_asia" {
		t.Errorf("roles[0] = %+v", roles[0])
	}
}
