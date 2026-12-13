# Waybar との連携

Waybar の custom モジュールで apcheck を使う設定。

## モジュールの設定

```jsonc
"custom/stamina": {
    "exec": "apcheck waybar",
    "return-type": "json",
    "interval": 60,
    "signal": 8,
    "on-click": "apcheck refresh --signal 8"
}
```

- 表示は `--text` / `--tooltip` で設定ファイルのテンプレートを上書きできる。書き方は [config.md](config.md#テンプレートで使える値) を参照。例: `"exec": "apcheck waybar --text '{{range .Games}}{{.Icon}}{{.Current}} {{end}}'"`
- Waybar の PATH に apcheck が無いとき（`go install` の既定の配置先 `~/go/bin` を PATH に入れていないときなど）は、`exec` を絶対パスで書く
- `interval` ごとに `apcheck waybar` が起動する。HoYoLAB への問い合わせは `refresh_interval` ごとなので、60 秒でも API を叩きすぎない
- `apcheck waybar` は設定やフラグの誤り、未ログインでも終了コード 0 で JSON を出すので、モジュールが消えない。原因はツールチップに出る
- マルチモニターでバーが複数あっても、問い合わせと通知はそれぞれ 1 回だけ

## class とスタイル

出力の `class` には次の値が入る。`percentage` には一番満タンに近いゲームの割合が入る。

| class | 条件 |
|---|---|
| `full` | いずれかのゲームが満タン |
| `near-full` | いずれかのゲームが `near_full_ratio` 以上（`full` のときは付かない） |
| `<key>-full` / `<key>-near-full` | ゲームごとの状態（`hsr-full` など）。key は `gi` / `hsr` / `zzz` |
| `stale` | 取得に失敗し、前回の値を表示している |
| `auth-error` | Cookie が無い、または期限切れ |
| `error` | 表示できる値が無い、または設定の誤り |

`alt` には全ゲームをまとめた状態が 1 つ入る。`full`（いずれかが満タン）、`near-full`、`normal`、`error`（表示できる値が無い）のどれか。Waybar の `format-icons` で、状態ごとにアイコンを変えられる。

```jsonc
"format": "{icon} {}",
"format-icons": { "full": "", "near-full": "", "normal": "", "error": "" }
```

```css
#custom-stamina.near-full { color: #f9e2af; }
#custom-stamina.full      { color: #f38ba8; }
#custom-stamina.stale     { opacity: 0.6; }
#custom-stamina.hsr-full  { border-bottom: 2px solid #cba6f7; }
```

## 表示をすぐに更新する

`apcheck refresh --signal N` は取得のあとで、自分のユーザーの waybar に SIGRTMIN+N を送る（`pkill -RTMIN+N waybar` 相当）。モジュールの `"signal"` と同じ N を渡すと、Waybar はすぐに `apcheck waybar` を実行し直す。

- 取得に失敗しても送るので、失敗の表示にすぐ切り替わる
- glibc と musl で SIGRTMIN の値が違うため、waybar のバイナリから判断する
- N は 1〜29
