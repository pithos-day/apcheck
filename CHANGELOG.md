# Changelog

このプロジェクトの主な変更を記録します。書式は [Keep a Changelog](https://keepachangelog.com/ja/1.1.0/) に、バージョンは [Semantic Versioning](https://semver.org/lang/ja/) に従います。1.0.0 になるまでは、マイナーバージョンが上がるときに後方互換性のない変更が入ることがあります。

## [0.1.0] - 2026-12-13

最初のリリースです。HoYoLAB の非公開 API を使うため、HoYoLAB 側の変更で動かなくなることがあります。

### Added

- 原神・崩壊：スターレイル・ゼンレスゾーンゼロのスタミナを取得する `status` / `refresh` コマンドを追加しました。`status` は `--json` で JSON を出力できます。
- Waybar の custom モジュール用の JSON を出す `waybar` コマンドを追加しました。エラーでも終了コード 0 で JSON を出し、`class`（全体とゲームごとの満タン・満タン間近、`stale`、`auth-error`、`error`）、`alt`、`percentage` を含みます。
- `waybar` の表示を Go のテンプレートで変えられるようにしました。設定ファイルの `waybar.text` / `waybar.tooltip` か、`--text` / `--tooltip` で指定します。
- 取得結果を `$XDG_CACHE_HOME/apcheck/cache.json` にキャッシュし、`refresh_interval`（既定 30 分）の間は満タンまでの残り時間から現在のスタミナを計算するようにしました。複数のプロセスが同時に動いても、HoYoLAB に問い合わせるのは 1 プロセスだけです。
- 取得に失敗したときは前回の値を表示し、5 分（Cookie の期限切れなら `refresh_interval`）は取り直さないようにしました。
- `refresh --signal N` で、取得のあとに Waybar へ SIGRTMIN+N を送れるようにしました。glibc と musl の SIGRTMIN の違いは Waybar のバイナリから判断します。
- 満タンが近づくと `notify-send` でデスクトップ通知を送るようにしました。`notify.enabled = true` で `waybar` の実行時に判定し、Waybar を使わない場合は `notify` コマンドを定期的に呼びます。通知は満タンの周期ごとに 1 回だけで、送る前に古いデータは取り直して確かめます。
- Cookie を確認して保存する `login`、消す `logout`、紐づいたロールを一覧する `accounts` を追加しました。Cookie は既定で Secret Service（gnome-keyring など）に保存し、使えない場合や `--store file` のときはパーミッション 0600 のファイルに平文で保存します。
- 設定ファイル `$XDG_CONFIG_HOME/apcheck/config.toml` と、雛形を作る `config init`、ファイルの場所を表示する `config path` を追加しました。
- 終了コードを分けました（引数の誤りは 2、Cookie が無いか期限切れなら 3）。

[0.1.0]: https://github.com/pithos-day/apcheck/releases/tag/v0.1.0
