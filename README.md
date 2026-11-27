# mahoyo-save-transfer

> [!NOTE]
> 自分のセーブを移すために作った個人用のツールです。メンテナンスはしません。Issue や Pull Request にも基本的に対応しません。
> 動作は 2026 年 11 月時点の Steam 版と iOS 版でだけ確かめています。ゲームのアップデートで形式が変わると、正しく動かなくなる可能性があります。

iOS 版「魔法使いの夜」(com.aniplex.mahoyo) の進行状況を、Steam 版 (WITCH ON THE HOLY NIGHT) に移すための CLI です。

移せるもの（Steam 版の `Witch.gdb` に書き込む）:

- スクリプトの既読（既読スキップ）
- 章クリアフラグ（Archive の章・サイドストーリーの表示）
- TEA TIME・OPENING の既読
- BGM の開放
- 既読範囲で立つシステム変数
- CG の開放

セーブスロット (`.sud`) は移せません。形式は解析しましたが、作ったセーブがロード時にエラーになります。読み取り (`sud-dump`) だけ入っています。

## インストール

```sh
go install github.com/pithos-day/mahoyo-save-transfer/cmd/mahoyo-save-transfer@latest
```

## 使い方

以下では、ゲームフォルダを `GAME` に入れておきます。

```sh
GAME="$HOME/.steam/steam/steamapps/common/WITCH ON THE HOLY NIGHT"
```

### 1. iOS のセーブを取り出す

iPhone / iPad のバックアップから `AppDomain-com.aniplex.mahoyo` を取り出しておきます（`udat.bin` があるフォルダ）。

```sh
mahoyo-save-transfer ios-extract -o ios-saves <udat.bin があるフォルダ>
```

`savesys.dat`（既読などのシステムデータ）と `save*.dat`（セーブスロット）が出てきます。

途中まで読んだ章がある場合は、いちばん進んだセーブスロットが PC 版のどのテキストに当たるかを調べます。

```sh
mahoyo-save-transfer ios-where -game "$GAME" ios-saves/save*.dat
```

```
save00005.dat: 7_1 $008656  -stop 7_1:8656  　草十郎はむう、と眉間に<皺|しわ>を寄せる。
```

バックログの最後の本文を、PC 版の本文 (`script_text_ja.ctd`) と突き合わせています。

### 2. Witch.gdb を作る

**作業前に、ゲームを終了し、ゲームフォルダの `Witch.gdb` と `UserData` をバックアップしてください。**

```sh
mahoyo-save-transfer gdb-build -game "$GAME" -savesys ios-saves/savesys.dat -o Witch.gdb -stop 7_1:8656
```

- 元にするのはゲームフォルダの今の `Witch.gdb` です（`-gdb` で変えられます）。iOS 側の状況を足すだけで、PC 側で進めた分は消しません。
- `-stop <スクリプト>:<テキスト番号>` は、途中まで読んだ章です。その行の手前までを既読にします。`ios-where` が出した値をそのまま使えます。
- 結果は `gdb-dump` で確かめられます。

### 3. ゲームに入れる

できた `Witch.gdb` をゲームフォルダの `Witch.gdb` と置き換えます。Steam Cloud で競合が出たら、ローカル側を選んでください。

## コマンド

| コマンド | 内容 |
|---|---|
| `ios-extract` | iOS の `udat*.bin` からセーブファイルを取り出す |
| `ios-dump` | iOS のセーブファイルの項目を一覧する（`-full` で省略なし） |
| `ios-where` | iOS のセーブスロットが PC 版のどのテキストに当たるかを調べる |
| `gdb-build` | iOS の `savesys.dat` から進行状況を `Witch.gdb` に足す |
| `gdb-dump` | `Witch.gdb` の中身（既読・フラグ・CG）を表示する |
| `hfa` | ゲームのアーカイブ (`data*.hfa`) を一覧・展開する |
| `chs` | スクリプト (`.chs`) の命令や `Witch.gdb` への効果を表示する |
| `sdc` | `SDC FORMAT 1.00` を展開・符号化する |
| `sud-dump` | セーブスロット (`.sud`) のヘッダと状態データを表示する |

## 形式のメモ

詳しくは各パッケージのコメントにあります。

| ファイル | 形式 | パッケージ |
|---|---|---|
| iOS `udat*.bin` | MD5 + 難読化した目次 + スクランブルした zlib | `internal/ios` |
| iOS `save*.dat` / `savesys.dat` | 型・名前・値の項目の並び。既読は `sys_krkr_string` の JSON (`kag_already`) | `internal/ios` |
| `Witch.gdb` | SDC。既読ビットマップ、システム変数 256 個、フラグ 2048 ビット、CG 一覧 | `internal/gdb` |
| `data*.hfa` | `HUNEXGGEFA10` アーカイブ。中身は LenZu 圧縮 | `internal/hfa`, `internal/lenzu` |
| `*.chs` | `HunexCompiledScriptVer1.00` のバイトコード | `internal/chs` |
| `*.sud` | ヘッダ + サムネイル + SDC(DCFS(巻き戻し履歴フレーム)) | `internal/sud` |

iOS 版の進行状況はスクリプトの既読しか持っていないため、章クリア・BGM・システム変数は、既読範囲のスクリプトの命令を読んで求めています。PC 版で実際にプレイして立ったフラグと一致することを確かめています。

## ライセンス

GPL-3.0。`internal/lenzu` は [MahoyoHDRepack](https://github.com/nike4613/MahoyoHDRepack)（nike4613, GPLv3）の LenZuCompressor の展開処理を移植したものです。

ゲームのデータやセーブは含みません。手元にある自分のゲームとセーブにだけ使ってください。
