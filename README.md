# Gommodore Timer

Go + [Bubble Tea](https://github.com/charmbracelet/bubbletea) で作ったポモドーロタイマー TUI アプリ。

```
       🍅 GOMMODORE TIMER

        ── WORK SESSION ──

            24:37

████████████████░░░░░░░░  73%

    Session 3 of 4 until long break

─────────────────────────────────────
Today: 5 sessions | 2h 05m focused

s start  p pause  r reset  n skip  q quit
```

## インストール

```bash
go install github.com/ZONO33LHD/gommodore-timer@latest
```

または clone してビルド:

```bash
git clone https://github.com/ZONO33LHD/gommodore-timer.git
cd gommodore-timer
go build -o gommodore-timer .
```

## 使い方

```bash
# デフォルト設定で起動 (25分作業 / 5分休憩 / 15分長休憩)
./gommodore-timer

# 時間をカスタマイズ
./gommodore-timer --work 50m --short-break 10m --long-break 20m

# 短い時間でテスト
./gommodore-timer --work 10s --short-break 5s --long-break 15s

# 通知音を無効化
./gommodore-timer --sound=false
```

### CLIフラグ

| フラグ | デフォルト | 説明 |
|--------|-----------|------|
| `--work` | `25m` | 作業セッション時間 |
| `--short-break` | `5m` | 短い休憩時間 |
| `--long-break` | `15m` | 長い休憩時間 |
| `--long-break-after` | `4` | 長い休憩までの作業セッション数 |
| `--sound` | `true` | 通知音の有効/無効 |

## キー操作

| キー | 動作 |
|------|------|
| `s` | タイマー開始 / 完了後に次フェーズへ |
| `p` | 一時停止 / 再開 |
| `r` | 現在のフェーズをリセット |
| `n` | 次のフェーズへスキップ |
| `tab` | 統計オーバーレイの表示切替 |
| `q` | 終了 |

## フェーズサイクル

```
Work → Short Break → Work → Short Break → ... → (4回目のWork完了後) → Long Break → 繰り返し
```

## 技術スタック

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI フレームワーク
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - スタイリング
- [Bubbles](https://github.com/charmbracelet/bubbles) - ヘルプ表示・キーバインド
