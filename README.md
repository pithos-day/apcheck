# apcheck

HoYoverse のゲーム（原神・崩壊：スターレイル・ゼンレスゾーンゼロ）のスタミナを HoYoLAB から取得し、ターミナルや Waybar に表示する CLI。Linux 向け。
取得結果をキャッシュして回復分を手元で計算するので、HoYoLAB に問い合わせるのは既定で 30 分に 1 回で済み、満タンが近づくとデスクトップ通知も送れる。
詳しくは[ドキュメント](docs/README.md)を参照。

## インストール

必要なもの: Go 1.26 以上。通知を使うなら `notify-send`。

```sh
go install github.com/pithos-day/apcheck@latest
```

## 使い方

```sh
apcheck <コマンド> [オプション]
```

| コマンド | 説明 |
|---|---|
| `login [--stdin] [--store keyring\|file]` | HoYoLAB の Cookie を確認して保存する（既定 `keyring`）。詳しくは [docs/usage.md](docs/usage.md#cookie) |
| `logout` | 保存した Cookie とキャッシュを消す |
| `accounts [--json]` | アカウントに紐づいたゲームのロールを一覧する |
| `status [--json] [--refresh]` | スタミナを表で表示する |
| `refresh [--signal N]` | キャッシュを無視して取得する。`--signal` で Waybar に SIGRTMIN+N を送る |
| `waybar [--text T] [--tooltip T]` | Waybar 用の JSON を 1 行出力する。エラーでも終了コード 0。詳しくは [docs/waybar.md](docs/waybar.md#モジュールの設定) |
| `notify [--test]` | 満タンが近ければデスクトップ通知を送る。詳しくは [docs/config.md](docs/config.md#通知) |
| `config init [--force]` / `config path` | 設定ファイルの雛形を作る / ファイルの場所を表示する |
| `completion <shell>` / `version` | 補完スクリプトを出力する / バージョンを表示する |

- `-c`, `--config <path>`: 設定ファイル（既定 `$XDG_CONFIG_HOME/apcheck/config.toml`）。項目は [docs/config.md](docs/config.md#設定項目)
- `-g`, `--game gi,hsr,zzz`: 対象のゲームを一時的に上書きする（既定は設定で有効なもの）
- `-v`, `--verbose`: 取得するかの判断と取得のエラーを stderr に出す
- キャッシュの扱いと終了コード。詳しくは [docs/usage.md](docs/usage.md#キャッシュと取得)

例:

```sh
apcheck login                       # Cookie を貼り付けて保存する
apcheck status                      # 表で表示する
apcheck status --json --game hsr    # スターレイルだけを JSON で出す
apcheck refresh --signal 8          # 取り直して Waybar の表示を更新させる
```

## 開発

```sh
go test ./...
```

## ライセンス

MIT
