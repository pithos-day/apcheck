package cli

import (
	"os"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestMain(m *testing.M) {
	// 実際の Secret Service の Cookie を読んだり消したりしないよう、メモリ上の keyring に差し替える。
	keyring.MockInit()
	os.Exit(m.Run())
}
