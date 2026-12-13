# 使い方の詳細

README の「使い方」の続き。

## Cookie

1. ブラウザで https://www.hoyolab.com にログインする
2. 開発者ツールのネットワークタブで hoyolab.com へのリクエストを選び、`Cookie` ヘッダーの値をコピーする
3. `apcheck login` を実行して貼り付ける（入力は表示されない）。パイプで渡すときは `--stdin` を付ける

保存するのは認証に要るキー（`ltoken` / `ltuid` / `ltoken_v2` / `ltuid_v2` / `ltmid_v2`）だけ。保存前に HoYoLAB に問い合わせて、有効な Cookie か確かめる。

保存先は次のとおり。読むときは上から順に探す。

| 保存先 | 内容 |
|---|---|
| 環境変数 `APCHECK_COOKIE` | 設定されていれば最優先で使う。保存はしない |
| `$XDG_CONFIG_HOME/apcheck/cookie` | `--store file`、または keyring を使えなかったとき。パーミッション 0600 |
| Secret Service（gnome-keyring など） | `--store keyring`（既定）。`secret-tool lookup service apcheck username hoyolab` で確認できる |

ファイルを keyring より先に見るのは、ファイルを選んだ環境で keyring の解除ダイアログを出さないため。keyring が 3 秒応答しなければ諦める。

## キャッシュと取得

取得結果は `$XDG_CACHE_HOME/apcheck/cache.json` に保存し、次の場合だけ HoYoLAB に問い合わせる。

- 対象のゲームのデータが無いか、`refresh_interval`（既定 30 分）より古い
- `refresh` または `status --refresh` を実行した
- 通知を送りそうなときに、データが 5 分より古い（ゲームで使った分を反映するため）

それ以外は、満タンまでの残り時間から現在のスタミナを計算する。

- 取得に失敗したら前回の値で表示し、5 分は取り直さない。Cookie の期限切れなら `refresh_interval` まで待つ
- 複数のプロセスが同時に動いても、ロックファイルで問い合わせるのは 1 プロセスだけにする
- ロールの一覧は 24 時間ごとに取り直す
- 崩壊3rd など、対応していないゲームのロールは無視する

## 終了コード

`waybar` は常に 0 で終わる。それ以外のコマンドは次のとおり。

| コード | 意味 |
|---|---|
| 0 | 成功。取得に失敗してもキャッシュの値を表示できたときは、stderr に警告を出して 0 |
| 1 | その他のエラー |
| 2 | 引数の誤り |
| 3 | Cookie が無い、または期限切れ |

## status --json の形

```json
{
  "fetched_at": "2026-12-13T16:42:21+09:00",
  "stale": false,
  "games": [
    {"key": "hsr", "name": "崩壊：スターレイル", "has_data": true, "current": 6, "max": 300,
     "recover_seconds": 105480, "full_at": "2026-12-14T22:00:21+09:00"}
  ]
}
```

- `fetched_at` は表示しているデータのうち最も古い取得時刻。一度も取得できていなければ `null`
- `stale` が `true` のときは、直近の取得の失敗を `error` に入れる
- `current` と `recover_seconds` は実行した時点に補間した値
