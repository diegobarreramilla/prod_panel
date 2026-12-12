# ProdPanel

[Español](../../README.md) · [English](README.en.md) · [Português](README.pt.md) · [中文](README.zh.md) · [हिन्दी](README.hi.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Русский](README.ru.md) · **日本語** · [한국어](README.ko.md)

開発者としてのあなたの活動を、壁紙の上に。作業時間、コミット、プルリクエスト、
最近のリポジトリを表示する、Linux と Windows 向けの控えめなパネルです。

<p>
  <img src="../img/dark.png" width="760" alt="ダークテーマとサンプルデータのタイルパネル">
</p>
<p>
  <img src="../img/settings.png" width="760" alt="プレビュー付きの設定ウィンドウ">
</p>

- **軽量：** 2 つのプロセスで合計約 45 MB、待機中の CPU 使用はほぼゼロ。
- **最新：** ローカルの変化はすぐに反映、GitHub は 2 分ごと。
- **プライベート：** 作業時間はあなたのコンピューターに、トークンはシステムのキーリングに保存。
- **自分好みに：** 形、テーマ、色、サイズ、セクションを即時プレビューで調整。
- **あなたの言語で：** スペイン語、英語、ポルトガル語、中国語、ヒンディー語、フランス語、ドイツ語、ロシア語、日本語、韓国語。

## インストール

| システム | パッケージ |
|---|---|
| Debian 13、Ubuntu 26.04 と派生ディストリビューション | `.deb` |
| Fedora | `.rpm` |
| その他の Linux | AppImage：実行権限を付けて開く |
| Windows 10 と 11 | `ProdPanel-Setup.exe` |
| Arch と派生ディストリビューション | ソースから（下記） |

リリースが公開されるまでは、GitHub の Actions タブの「Artifacts」からパッケージを
ダウンロードするか、`make deb`、`make rpm`、`make appimage` で作成してください
（Docker が必要です）。パッケージ版では、ログイン時にパネルが自動で開きます。
設定 → システム でオフにできます。

### ソースから（Arch、CachyOS、EndeavourOS…）

```sh
sudo pacman -S --needed go cmake gcc qt6-declarative qt6-wayland layer-shell-qt kwindowsystem
make install
systemctl --user daemon-reload
systemctl --user enable --now prodpanel prodpanel-ui
~/.local/bin/prodpanel login      # GitHub に接続
```

更新：`make install && systemctl --user restart prodpanel prodpanel-ui`

架空のデータで先に試す：`make demo`。アンインストール：`make uninstall`

### GitHub に接続する

パネルの通知をクリックするか `prodpanel login` を実行すると、コードが表示されます。
github.com/login/device で入力すれば完了で、トークンを作る必要はありません。既定では
公開アクティビティ用の `read:user` だけを求めます。プライベートリポジトリ（設定 → 記録、
または `prodpanel login --private`）には GitHub が `repo` しか用意しておらず、これは
**書き込みも許可します**。ProdPanel が書き込むことはありません。`gh` でログイン済みなら
何も不要です。`prodpanel login --token` は手動で作ったトークンを受け付けます。

### 見かた

各タイルが伝えるのはひとつだけ。ポインターを合わせると詳細が表示されます：

- **作業時間：** リングは 1 日の目標です。
- **統計：** 最大 4 つまで選べます。
- **コントリビューション：** あなたの GitHub カレンダー。
- **要対応：** あなたの対応が必要なものを緊急度順に：CI が失敗している PR、
  あなたを待っているレビュー、未プッシュの作業、その他の PR。
- **リポジトリ：** 最近のもの。
- **タスク：** 優先度と期限の順に並ぶ ToDo。円をクリックで取り消し線、
  ダブルクリックで編集、ホイールで残りを表示、タイトルで今日・今週・今月に絞り込み。
  ターミナルからも：`prodpanel task add "銀行に電話" -p high -d tomorrow`。

ほとんどの項目はワンクリックでブラウザーで開けます。

### 設定

パネルを右クリックするか、ポインターを合わせると現れるアイコンを押すか、
アプリケーションメニューで「ProdPanel」を検索してください。

## デスクトップ環境

| | 状態 |
|---|---|
| KDE Plasma 6 (Wayland) | テスト済み |
| Hyprland、Sway、Niri、X11 | 動作するはず（未テスト） |
| GNOME (Wayland) | 通常のウィンドウ：背景に固定できません |
| macOS、Windows | 予定：[残りの作業](../DISTRIBUCION.md#windows-y-macos) |

## 作業時間の測りかた

これは推定値です。リポジトリ内でのファイル保存、git の使用、VS Code での
アクティビティを数えます。10 分未満の間隔の信号はひと続きの作業とみなし、
それより長い中断は加算しません。2 つのプロジェクトを同時に作業しても二重には
数えません。何も変更せずにコードを読むだけでは記録されないことがあり、
リポジトリに書き込むプログラムは時間を加算することがあります。

## その他

その他のドキュメントはスペイン語です。

[設定](../CONFIGURACION.md) · [アーキテクチャ](../ARQUITECTURA.md) · [言語とタイルの追加](../EXTENDER.md) · [計画と段階](../PLAN.md) · [配布](../DISTRIBUCION.md) · [インストール計画](../PLAN_INSTALACION.md) · [連携](../INTEGRACIONES.md) · [ブランチと PR](../CONTRIBUIR.md) · MIT ライセンス
