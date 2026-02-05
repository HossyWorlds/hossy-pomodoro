# pomo - ポモドーロタイマーCLI

ターミナルで使えるシンプルなポモドーロタイマー。指定した時間が経つと通知音でお知らせします。

## 必要なもの

- macOS
- Go 1.21 以上

## インストール

```bash
go install github.com/HossyWorlds/pomo@latest
```

`$HOME/go/bin` にPATHが通っていない場合は、`~/.zshrc` に以下を追加してください：

```bash
export PATH="$PATH:$HOME/go/bin"
```

追加後、設定を反映します：

```bash
source ~/.zshrc
```

## 使い方

```bash
# 25分のポモドーロを開始
pomo start 25

# 通知音を指定して開始
pomo start 25 --sound frog
```

## 通知音の一覧

デフォルトは `sosumi` です。`--sound` オプションで以下から選べます：

| 名前 | 雰囲気 |
|------|--------|
| basso | 低い警告音 |
| blow | 吹く音 |
| bottle | 瓶を吹く音 |
| frog | カエル |
| funk | ファンキー |
| glass | ガラス |
| hero | ヒーロー登場風 |
| morse | モールス信号 |
| ping | ピン |
| pop | ポップ |
| purr | 猫のゴロゴロ |
| sosumi | 昔のMac名物音（デフォルト） |
| submarine | 潜水艦ソナー |
| tink | 軽い金属音 |

音を事前に確認したい場合：

```bash
afplay /System/Library/Sounds/Frog.aiff
```
