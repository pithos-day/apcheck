package hoyolab

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"time"
)

// dsSalt は HoYoLAB のウェブ版（client_type 5）が DS ヘッダーの生成に使う salt。
// HoYoLAB 側の更新で変わることがあり、変わると retcode 10001 などで弾かれる。
const dsSalt = "6s25p5ox5y14umn1p61aqyyvbvvl3lrt"

const dsAlphabet = "abcdefghijklmnopqrstuvwxyz0123456789"

// dynamicSecret は DS ヘッダーの値 "<unix 秒>,<6 文字の乱数>,<md5>" を作る。
func dynamicSecret(now time.Time, rng *rand.Rand) string {
	t := now.Unix()
	r := make([]byte, 6)
	for i := range r {
		r[i] = dsAlphabet[rng.IntN(len(dsAlphabet))]
	}
	sum := md5.Sum(fmt.Appendf(nil, "salt=%s&t=%d&r=%s", dsSalt, t, r))
	return fmt.Sprintf("%d,%s,%s", t, r, hex.EncodeToString(sum[:]))
}
