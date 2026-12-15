# AdAdd

> **Sponsor Collaboration Platform**

AdAdd は、技大祭における協賛業務を一元管理するためのプラットフォームです。

企業管理・営業進捗・協賛メニュー管理・協賛金管理など、複数の部門に分散している情報を統合し、協賛業務全体を支援します。

---

## Vision

協賛業務をもっとシンプルに。

AdAdd は、業務そのものを変えるのではなく、業務の状態を一元管理し、誰でも現在の状況を把握できる環境を提供します。

---

## ⚠️ 注意: 認証について

API の認証は、Google ログインで発行する AdAdd の JWT（セッション）です（`spec/api.md#Authentication`）。リクエストのたびにユーザーの有効状態とロールを MySQL で確認します。

開発時の起動方法は2つです（`spec/development.md#Development Modes`）。

* **モックモード**：`apps/web` で `npm run dev:mock`。ログイン画面でロールごとのユーザーを選んで、各ロールの画面を確認できます。
* **MySQL モード**：`docker compose up -d` のあと `apps/web` で `npm run dev`。本番と同じく Google でログインします（AdAdd にユーザー登録が必要）。

`JWT_SECRET` は開発でも必須です。設定しないと API が起動しません。ルートの `.env`（`.env.example` を参照）に、長いランダムな値を入れてください。

**本番は `docker-compose.yml` ではなく `compose.production.yml` で動かします**（`spec/operations.md#Production Configuration`）。

---

## Features

* 年度管理
* 企業管理
* 年度企業管理
* 協賛契約管理
* 協賛進捗管理
* 協賛メニュー管理
* 協賛金管理
* 権限管理
* Google Drive連携
* Google Forms連携

---

## Design Principles

本プロジェクトでは以下の原則を重視します。

* Business First
* Domain Driven Design
* Documentation First
* AI Driven Development
* Single Source of Truth

設計を十分に行ってから実装を開始します。

---

## Tech Stack

### Frontend

* Next.js
* TypeScript
* Tailwind CSS
* shadcn/ui

### Backend

* Go
* Echo
* GORM

### Database

* MySQL

### External Services

* Google Drive
* Google Forms
* Google Groups

---

## Repository Structure

```text
.
├── README.md
├── CLAUDE.md
├── spec/
├── docs/
├── apps/
├── packages/
├── database/
└── .github/
```

---

## Documentation

### Project

* `spec/vision.md`
* `spec/business.md`
* `spec/requirements.md`
* `spec/usecase.md`

### Design

* `spec/domain.md`
* `spec/model.md`
* `spec/masters.md`
* `spec/architecture.md`
* `spec/frontend.md`
* `spec/backend.md`
* `spec/database.md`
* `spec/api.md`

### Development

* `spec/development.md`

### Operations

* `spec/operations.md`（本番DBの作成・最初の管理者・初期データ移行・デプロイ・運用手順）

### Architecture Decision Records

* `spec/decisions/`

---

## Development Process

本プロジェクトでは次の順序で開発を行います。

```text
Business
    ↓
Requirements
    ↓
Domain
    ↓
Architecture
    ↓
Implementation
    ↓
Test
```

設計が完了していない機能は実装しません。

---

## Development Philosophy

* 業務を理解してから設計する
* 実装より設計を優先する
* ドメインモデルを中心に設計する
* MySQL を唯一の正（Single Source of Truth）とする
* Google Workspace は既存業務との連携手段として利用する

---

## Current Scope

### Included

* 年度管理
* 企業管理
* 年度企業管理
* 協賛契約管理
* 協賛メニュー管理
* 協賛金管理
* 履歴管理
* 権限管理
* 請求書・領収書PDFの生成(既存データからオンデマンド、FR-015)

### Not Included

* メール送信機能
* AIアシスタント
* 広告制作
* 財務処理

これらは既存業務・既存システムと連携して運用します。

---

## Getting Started

### 前提

* Docker Engine + Docker Compose v2
* Node.js 22+（フロントエンド開発用）
* Go（バックエンド開発用）
* Google Cloud の OAuth クライアント（ログインに必要）

### 開発環境の起動

1. `.env.example` を参考に `.env` をルートに作成し、`JWT_SECRET` と `GOOGLE_CLIENT_ID` を設定する。

2. バックエンド + DB を起動する。

```bash
docker compose up -d
```

3. フロントエンドを起動する。

```bash
cd apps/web
npm install
npm run dev        # MySQL モード（Google ログイン）
# または
npm run dev:mock   # モックモード（ロール選択でログイン）
```

4. http://localhost:3000 を開く。

詳しくは `spec/development.md` を参照。

### 本番環境

本番は Docker Compose で web / api / mysql の3サービスを動かし、Cloudflare Tunnel で公開します（`spec/decisions/0008-hosting-cloudflare-tunnel.md`）。

```bash
# .env.production.example を参考に .env.production を作成してから
docker compose -f compose.production.yml --env-file .env.production up -d --build
```

運用手順は `spec/operations.md` を参照。

---

## Roadmap

### Phase 1

* Business Analysis
* Requirements Definition

### Phase 2

* Domain Design
* Database Design
* API Design

### Phase 3

* MVP Development

### Phase 4

* Production Release

---

## License

This project is licensed under the MIT License.
