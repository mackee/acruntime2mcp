# Design Document

## Overview
本機能は、acruntime2mcp の起動時に AgentCore Runtime の capabilities を取得し、疎通確認フェーズとして扱うための設計を定義する。起動時点で通信可否を判定し、失敗を即時にユーザーへ通知することで、実行時の不確実性を低減する。

本設計は既存の stdio ベース MCP プロキシ構造を維持しつつ、起動前ハンドシェイクを追加する拡張である。MCP ライフサイクルに基づき initialize を送信し、成功後に通常リクエストの受付を開始する。

### Goals
- 起動時に AgentCore Runtime の capabilities を取得し、疎通確認として扱う
- ハンドシェイク完了前のリクエスト受付を防止する
- 成功／失敗の状態をユーザーに明確に伝える

### Non-Goals
- 取得した capabilities をローカル initialize 応答へ反映すること
- 自動リトライ戦略やバックオフの詳細設計
- MCP SDK 導入や通信層の全面刷新

## Requirements Traceability

| Requirement | Summary | Components | Interfaces | Flows |
|-------------|---------|------------|------------|-------|
| 1.1 | 起動時に initialize を送信 | StartupHandshakeCoordinator | StartupHandshakeService | StartupHandshakeSequence |
| 1.2 | 成功時に ready 状態へ | StartupHandshakeCoordinator | StartupHandshakeService | StartupHandshakeSequence |
| 1.3 | 完了前は要求を受け付けない | MainStartupGate | StartupGate | StartupHandshakeSequence |
| 1.4 | 毎起動で実施 | MainStartupGate | StartupGate | StartupHandshakeSequence |
| 2.1 | 送信失敗で初期化停止 | StartupHandshakeCoordinator | StartupHandshakeService | StartupHandshakeSequence |
| 2.2 | 無効応答を失敗扱い | StartupHandshakeCoordinator | StartupHandshakeService | StartupHandshakeSequence |
| 2.3 | エラー内容を表示 | StartupStatusReporter | StatusReporter | StartupHandshakeSequence |
| 3.1 | 成功メッセージ表示 | StartupStatusReporter | StatusReporter | StartupHandshakeSequence |
| 3.2 | 対象識別子を含める | StartupStatusReporter | StatusReporter | StartupHandshakeSequence |
| 3.3 | 進行中表示 | StartupStatusReporter | StatusReporter | StartupHandshakeSequence |

## Architecture

### Existing Architecture Analysis (if applicable)
- main で AWS クライアントと ProxyServer を生成し、stdio ループで MCP リクエストを処理する
- initialize はローカルで処理し、それ以外は AgentCore Runtime へ転送する
- MCP セッション ID は Proxy が生成し、全リクエストで共有している

### Architecture Pattern & Boundary Map
**Architecture Integration**:
- Selected pattern: 起動時プリフライトハンドシェイク
- Domain/feature boundaries: 起動制御、ハンドシェイク、リクエスト転送を分離
- Existing patterns preserved: 既存の ProxyServer と AgentCoreProxy の責務を維持
- New components rationale: ハンドシェイク制御と状態通知を独立させ、要件 2/3 を明確化
- Steering compliance: 単一責務と依存方向の維持

```mermaid
graph TB
  subgraph LocalProcess
    Main[Main]
    StartupHandshake[Startup Handshake]
    StartupReporter[Startup Reporter]
    ProxyServer[Proxy Server]
    AgentCoreProxy[AgentCore Proxy]
  end
  subgraph AwsRuntime
    AgentCoreRuntime[AgentCore Runtime]
  end
  LocalClient[Local Client] --> ProxyServer
  Main --> StartupHandshake
  StartupHandshake --> AgentCoreProxy
  StartupReporter --> Main
  ProxyServer --> AgentCoreProxy
  AgentCoreProxy --> AgentCoreRuntime
```

### Technology Stack & Alignment

| Layer | Choice / Version | Role in Feature | Notes |
|-------|------------------|-----------------|-------|
| CLI | Go 1.25.6 | 起動ハンドシェイク制御 | 既存構成を維持 |
| Backend / Services | AWS SDK v2 | AgentCore Runtime 呼び出し | 既存の InvokeRuntime を利用 |
| Protocol | MCP | initialize による capabilities 取得 | MCP ライフサイクル準拠 |
| Observability | 標準出力／標準エラー | 成功／失敗／進行中の表示 | 新規要件 3 に対応 |

## System Flows

```mermaid
sequenceDiagram
  participant Operator
  participant Main
  participant Handshake
  participant AgentCoreRuntime
  participant ProxyServer
  Operator->>Main: start
  Main->>Handshake: start handshake
  Handshake->>AgentCoreRuntime: initialize request
  AgentCoreRuntime-->>Handshake: initialize result
  Handshake-->>Main: success or failure
  Main->>Operator: status message
  Main->>ProxyServer: start stdio loop
```

## Components & Interface Contracts

| Component | Domain/Layer | Intent | Req Coverage | Key Dependencies (P0/P1) | Contracts |
|-----------|--------------|--------|--------------|--------------------------|-----------|
| StartupHandshakeCoordinator | Startup | initialize を送信し結果を判定 | 1.1, 1.2, 2.1, 2.2 | AgentCoreProxy (P0), StatusReporter (P1) | Service, State |
| MainStartupGate | Startup | ハンドシェイク完了まで stdin 受付を開始しない | 1.3, 1.4 | StartupHandshakeCoordinator (P0) | Service |
| StartupStatusReporter | UI | 進行中／成功／失敗をユーザーに表示 | 2.3, 3.1, 3.2, 3.3 | StdIO (P1) | Service |
| ProxyServer | MCP | MCP 受付と転送 | 1.3 | AgentCoreProxy (P0) | Service |
| AgentCoreProxy | Integration | AgentCore Runtime へ転送 | 1.1, 2.1 | AWS SDK (P0) | Service |

### Startup / Control Layer

#### StartupHandshakeCoordinator

| Field | Detail |
|-------|--------|
| Intent | 起動時に initialize を送信し、応答検証を行う |
| Requirements | 1.1, 1.2, 2.1, 2.2 |

**Responsibilities & Constraints**
- initialize リクエストを構築し、AgentCore Runtime に送信する
- 応答から capabilities と serverInfo を取得し、空や無効な応答は失敗として扱う
- 成功時に ready 状態を返す
- MCP セッション ID は通常リクエストと共有する

**Dependencies**
- Inbound: MainStartupGate — 起動シーケンス制御 (P0)
- Outbound: AgentCoreProxy — AgentCore Runtime 呼び出し (P0)
- Outbound: StartupStatusReporter — 進行中／成功／失敗通知 (P1)

**Contracts**: Service [x] / API [ ] / Event [ ] / Batch [ ] / State [x]

##### Service Interface
```go
package handshake

import "context"

type StartupHandshakeService interface {
	Run(ctx context.Context) (HandshakeResult, error)
}

type HandshakeResult struct {
	ProtocolVersion string
	ServerInfo      ServerInfo
	Capabilities    map[string]json.RawMessage
}

type ServerInfo struct {
	Name    string
	Version string
}
```
- Preconditions:
  - AgentCore Runtime ARN と MCP セッション ID が設定済み
  - 送信 payload が initialize 形式である
- Postconditions:
  - 成功時は capabilities を返し ready 状態となる
  - 失敗時は error を返し起動を停止する
- Invariants:
  - initialize はセッション内の最初のリクエストとして送信される

**Implementation Notes**
- Integration: `InvokeRuntime` を通じて initialize payload を送信する
- Validation: `protocolVersion` と `capabilities` の存在確認
- Risks: 起動遅延と MCP バージョン不一致

#### StartupStatusReporter

| Field | Detail |
|-------|--------|
| Intent | 起動状態のユーザー通知 |
| Requirements | 2.3, 3.1, 3.2, 3.3 |

**Responsibilities & Constraints**
- 進行中／成功／失敗のメッセージをユーザーに表示する
- 成功時は対象の AgentCore Runtime 識別子を含める

**Dependencies**
- Inbound: MainStartupGate — 状態通知 (P0)
- Outbound: StdIO — 画面出力 (P1)

**Contracts**: Service [x] / API [ ] / Event [ ] / Batch [ ] / State [ ]

##### Service Interface
```go
package reporter

type StatusReporter interface {
	OnStart(target string)
	OnSuccess(target string)
	OnFailure(target string, err error)
}
```
- Preconditions:
  - target は AgentCore Runtime 識別子である
- Postconditions:
  - 進行中／成功／失敗がユーザーに見える形で出力される
- Invariants:
  - 起動フロー内で少なくとも OnStart が呼ばれる

### MCP / Integration Layer

#### MainStartupGate

| Field | Detail |
|-------|--------|
| Intent | ハンドシェイク完了後に stdio 受付を開始する |
| Requirements | 1.3, 1.4 |

**Responsibilities & Constraints**
- ハンドシェイク成功まで stdio ループを開始しない
- 失敗時はプロセスを非正常終了させる

**Dependencies**
- Inbound: Operator — 起動操作 (P0)
- Outbound: StartupHandshakeCoordinator — 起動判定 (P0)

**Contracts**: Service [x] / API [ ] / Event [ ] / Batch [ ] / State [ ]

**Implementation Notes**
- Integration: main の起動シーケンスに組み込み
- Validation: 失敗時の終了コードとエラーメッセージ
- Risks: 起動前に stdin データが到達するケース

## Data Models

### Domain Model
- 起動ハンドシェイクの状態（InProgress / Succeeded / Failed）を一時的に扱う

### Logical Data Model

**Structure Definition**:
- MCP initialize request/response の最小表現を保持

```go
package mcpmodel

type InitializeRequest struct {
	JSONRPC string           `json:"jsonrpc"`
	ID      int              `json:"id"`
	Method  string           `json:"method"`
	Params  InitializeParams `json:"params"`
}

type InitializeParams struct {
	ProtocolVersion string                 `json:"protocolVersion"`
	ClientInfo      ClientInfo             `json:"clientInfo"`
	Capabilities    map[string]json.RawMessage `json:"capabilities"`
}

type ClientInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type InitializeResult struct {
	ProtocolVersion string                     `json:"protocolVersion"`
	ServerInfo      ServerInfo                 `json:"serverInfo"`
	Capabilities    map[string]json.RawMessage `json:"capabilities"`
}
```

**Consistency & Integrity**:
- initialize 応答は必須フィールドの存在確認を行う
- `capabilities` は空であっても構造が存在することを要求する

### Data Contracts & Integration
- initialize は MCP JSON-RPC 形式で送信し、AgentCore Runtime へ payload として渡す

## Error Handling

### Error Strategy
- 送信失敗・無効応答は即時エラーとして処理し、起動を停止する
- エラー内容はユーザー向けに短く明確に表示する

### Error Categories and Responses
- **User Errors** (4xx): ARN 不正や認証失敗は起動エラーとして表示
- **System Errors** (5xx): AgentCore Runtime 側の失敗は再試行せず終了
- **Business Logic Errors** (422): MCP 応答不整合は失敗扱い

### Monitoring
- 進行中／成功／失敗のログ出力を標準出力・標準エラーに記録

## Testing Strategy

- Unit Tests:
  - initialize payload 生成
  - 応答バリデーション（空、欠損、無効 JSON）
  - エラーのユーザー向けメッセージ化
- Integration Tests:
  - 起動時ハンドシェイク成功で stdio 受付開始
  - 失敗時に起動停止し、stderr に理由が出る
- E2E/UI Tests (if applicable):
  - CLI 起動時の進行中／成功／失敗表示の確認

## Security Considerations
- AWS 認証情報の取り扱いは既存方針に従う
- 追加の認可判断は行わず、既存の SigV4 認証に依存する

## Performance & Scalability
- 起動時の追加レイテンシが発生するため、タイムアウトの導入を検討する
- 通常リクエストの性能には影響を与えない設計とする
