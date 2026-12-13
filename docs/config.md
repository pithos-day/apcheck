# 設定ファイル

`$XDG_CONFIG_HOME/apcheck/config.toml` の書き方。`apcheck config init` で既定値を書いた雛形を作れる。ファイルが無ければ既定値で動き、書かなかった項目も既定値になる。

## 設定項目

| 項目 | 既定 | 説明 |
|---|---|---|
| `refresh_interval` | `"30m"` | HoYoLAB から取り直す間隔。`1m` 未満にはできない |
| `near_full_ratio` | `0.9` | 上限に対する割合がこれ以上なら Waybar の class に `near-full` を付ける |
| `waybar.text` | アイコンと現在値 | バーに出す文字列のテンプレート |
| `waybar.tooltip` | 現在値・完全回復までの時間・最終取得時刻 | ツールチップのテンプレート |
| `notify.enabled` | `false` | `waybar` の実行時に満タン通知を送る |
| `notify.before` | `["30m", "0s"]` | 満タンまでの残りがこの値になったら通知する |
| `notify.grace` | `"1h"` | 通知すべき時刻からこれ以上たっていたら送らない |
| `games.<gi\|hsr\|zzz>.enabled` | `true` | 表示するか |
| `games.<gi\|hsr\|zzz>.icon` | Nerd Font のアイコン | テンプレートの `.Icon` |
| `games.<gi\|hsr\|zzz>.uid` | なし | 同じゲームに複数のロールがあるときに使うロールの UID（`apcheck accounts` で確認する） |

Nerd Font のアイコンは私用領域の文字なので、`"\U000F051B"` のようにエスケープで書くと消えにくい。

## テンプレートで使える値

`waybar.text` と `waybar.tooltip` は Go の [text/template](https://pkg.go.dev/text/template) で書く。

| 値 | 内容 |
|---|---|
| `.Games` | 有効なゲームの一覧。`{{range .Games}}...{{end}}` で回す |
| `.FetchedAt` | 最後に取得した時刻（`15:04:05`）。未取得なら `-` |
| `.Stale` | 直近の取得に失敗していれば `true` |
| `.Error` | 直近の取得の失敗の内容 |

`.Games` の各要素:

| 値 | 内容 |
|---|---|
| `.Key` / `.Name` / `.Icon` | `hsr` などの短い名前 / 表示名 / アイコン |
| `.Current` / `.Max` | 現在値 / 上限。未取得なら `--` |
| `.FullIn` | 満タンまでの残り（`01h18m`）。満タンなら `-` |
| `.FullAt` | 満タンになる時刻（`17:32`、日付が変われば `12/14 17:32`）。満タンなら `full` |
| `.Full` / `.NearFull` / `.HasData` | 満タンか / `near_full_ratio` 以上か / 取得できているか |
| `.Percent` | 上限に対する割合（0〜100） |

例: 満タンのゲームだけ色を変える（Waybar は Pango マークアップを解釈する）。

```toml
[waybar]
text = '{{range .Games}}{{if .Full}}<span color="#f38ba8">{{.Icon}} {{.Current}}</span>{{else}}{{.Icon}} {{.Current}}{{end}} {{end}}'
```

## 通知

`notify.enabled = true` にすると、`waybar` を実行するたびに通知の判定をする。Waybar を使わないときは `apcheck notify` を cron などから定期的に呼ぶ（こちらは `notify.enabled` に関係なく通知する）。

- `notify.before` の各値について、満タンの周期ごとに 1 回だけ送る。同時に複数の条件を満たしたら、満タンに一番近いものだけ送る
- スタミナを使って満タンの予測時刻が後ろにずれたら、新しい周期として数え直す
- スリープ明けなどで、送るべき時刻を `notify.grace` より過ぎていたら送らない
- 送る前に、データが 5 分より古ければ HoYoLAB から取り直して確かめる
- 通知は `notify-send` で送る。`apcheck notify --test` で届くか確かめられる
