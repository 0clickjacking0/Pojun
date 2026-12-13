<div align="center">

[🇨🇳 中文](README.md) | [🇬🇧 English](README.en.md) | [🇷🇺 Русский](README.ru.md) | **🇯🇵 日本語** | [🇰🇷 한국어](README.ko.md)

<img src="screenshots/ja/pojun-dashboard.png" width="720" alt="Pojun — コンソール"/>

# Pojun — AI自動ペネトレーションテストプラットフォーム

**一言の目標から実証可能な脆弱性レポートまで**

[![Release](https://img.shields.io/github/v/release/chu0119/Pojun?label=バージョン&color=red)](https://github.com/chu0119/Pojun/releases)
[![CI](https://img.shields.io/github.com/chu0119/Pojun/actions/workflows/ci.yml/badge.svg)](https://github.com/chu0119/Pojun/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-AGPL--3.0-blue)](LICENSE)
![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white)
![Platform](https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20Docker-lightgrey)
![Docker](https://img.shields.io/badge/Docker-ghcr.io-2496ED?logo=docker&logoColor=white)

**Goモノリシックバックエンド** · **Next.js組み込みフロントエンド** · **PostgreSQL** · **マルチエージェント自律実行** · **フルエビデンストレイル**

</div>

---

## Pojunとは？

Pojunは、**AI駆動の自律的ペネトレーションテストプラットフォーム**です。目標の分解からエクスプロイト、レポート作成まで、許可された範囲内で完全なエビデンスと誠実な終了ステータスを管理します。

| | 一般的なアプローチ | Pojun |
|---|---|---|
| タスク完了 | モデルの自己評価 / ラウンド予算の枯渇 | 目標 + 受入基準 + `goal_met`ゲート；未達成目標は「未完了」として記録 |
| 脆弱性確認 | スキャナー出力をそのままレポートに | エビデンスグレーディング + 機械的検証 + 対抗的自己チェック |
| レポート | 検出結果をMarkdownに連結 | Wordレベルの成果物：目標達成状況、トラフィックエビデンス、再テスト記録、修復ロードマップ |
| 長時間タスク | コンテキスト超過 → 忘却 | Index / Summary / Raw 3層コンテキスト + 圧縮 + 価値ウォッチドッグ |
| スコープ制御 | プロンプトに「範囲外禁止」 | タスクスコープ + 書き戻しガード + ネイティブHTTPハード制約 |
| 出口 | トラフィックの実際の出口が不明 | タスクごとの出口受領書：ロール、キャプチャ、プロキシプール、UA |
| コスト | 単一チャネルでレート制限まで燃焼 | マルチチャネルローテーション + サーキットブレーカー + ロールルーティング |

実環境テスト済み（Kaliデプロイ、実際の許可されたエンゲージメント）：12タスク、56,000+ツール呼び出し、**295の確認済み脆弱性**（重大28 / 高危険140）、2,752アセットノード — 完全無人。

---

## クイックスタート

**Linux（Debian / Ubuntu / RHEL / Kali、root、完全自動対話式インストール）：**

```bash
curl -fsSL https://github.com/chu0119/Pojun/releases/latest/download/install.sh | sudo bash
```

**macOS 13+（Apple Silicon / Intel、ワンコマンド、sudo不要）：**

```bash
curl -fsSL https://github.com/chu0119/Pojun/releases/latest/download/install.sh | bash
```

**Windows / Docker（ツールチェーンはイメージ内、ホストはゼロインストール）：**

```bash
git clone --depth 1 https://github.com/chu0119/Pojun.git pojun && cd pojun
cp .env.example .env
docker compose up -d
# → http://127.0.0.1:8787
```

**インストール後（3分でセットアップ）：**

1. `http://127.0.0.1:8787` を開く → 管理者パスワード設定（8文字以上）
2. 「モデル」でLLMチャネルを設定（≥2チャネル + ローテーション推奨）
3. 「ホスト環境」で必要なツールをインストール
4. 新規タスクを作成し、一行の目標を入力

---

## インターフェース

> すべてのスクリーンショットは `NEXT_PUBLIC_MOCK=1` の**合成デモデータ**を使用しています。

| ダッシュボード | タスクリスト |
| :---: | :---: |
| ![Dashboard](screenshots/ja/pojun-dashboard.png) | ![Tasks](screenshots/ja/pojun-tasks.png) |

| 検出結果 | 設定 |
| :---: | :---: |
| ![Findings](screenshots/ja/pojun-findings.png) | ![Settings](screenshots/ja/pojun-settings.png) |

| トラフィック | ログ |
| :---: | :---: |
| ![Traffic](screenshots/ja/pojun-traffic.png) | ![Logs](screenshots/ja/pojun-logs.png) |

---

## 主要機能

| # | 機能 | 概要 |
|---|---|---|
| 1 | マルチエージェント自律実行 | Plannerがインテントを発行、workerがCASで取得、main agentが対話を管理 |
| 2 | 目標ゲート | 各目標に検証可能な基準；未達成目標はクロージャをブロック |
| 3 | デュアルグラフアーキテクチャ | グローバルアセットグラフ × タスク別探索グラフ、アンカーで接続 |
| 4 | エビデンスグレーディングと回帰 | L1～L4エビデンス、4クラスのトラフィックバインディング、再生可能な回帰仕様 |
| 5 | コンテキスト経済 | Index ≤3KB / Summary ≤12KB / Raw オンデマンド |
| 6 | コストとモデルガバナンス | マルチチャネルローテーション、サーキットブレーカー、ロールルーティング、予算ゲート |
| 7 | スコープと出口 | プログラムプロファイル + ネイティブHTTP制約 + タスク別出口受領書 |
| 8 | 脆弱性インテリジェンス | NVD/KEV/GHSA/PoCタイムストリーム、重大30分高速レーン |
| 9 | Red teamとポストエクスプロイテーション | コールバックリスナー、ネイティブC2 + Payload Lab、92ツール |
| 10 | 品質エンジニアリング | 20評価シナリオ、A/B比較、OpenTelemetry、アクティビティ再生 |
| 11 | 配信 | Word / Markdown / 脆弱性ごとのdocx |
| 12 | マルチアタックサーフェス | ミニプログラム、APK、ソースコード、AI/LLM、クラウド/K8s、AD、無線 |
| 13 | 出口インフラ | プロキシプール、Clashサブスクリプション、SSHピボット、C2（3形式） |
| 14 | スケジューリングレジリエンス | ピークバレー自動一時停止、クラッシュ復旧、タイムアウト再起動 |
| 15 | i18n | 中国語、英語、ロシア語、日本語、韓国語；インストール時に選択、更新後も維持 |

---

## アーキテクチャ

**Goモノリシックバックエンド**（`cmd/pojun`）：HTTPサーバー + エンジンスケジューラ + MITMプロキシ + ツール実行。
**Next.jsフロントエンド**（`web/`）：静的エクスポート、`go:embed`で埋め込み。
**PostgreSQL**：唯一の永続ストア；デュアルグラフ（アセット × 探索）。

---

## セキュリティとコンプライアンス

**このツールは、個人の学習、コードリサーチ、ローカルでの技術検証のみを目的としています。**
オンラインシステムやWebサイトのテストには使用しないでください。許可される範囲：ソースコードの読解、
分離されたローカル環境での検証。禁止事項：オンラインシステムへのスキャン・調査・エクスプロイト
（許可の有無を問わず）、実際のペネトレーション、本番環境での使用、不正アクセス、データ窃取。

ユーザーは管轄区域内のすべての適用法令を遵守する必要があります。
**このツールの使用から生じるすべての法的責任はユーザーに帰属します。**

---

## ライセンス

**AGPL-3.0** — 派生作品（ネットワークサービスを含む）は同様にオープンソースとする必要があります。
詳細は[LICENSE](LICENSE)を参照。

---

<div align="center">

**Pojun** — 防御線の亀裂を見つけ、それを証明する。

</div>
