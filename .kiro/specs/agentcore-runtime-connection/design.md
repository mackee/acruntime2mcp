# Design Document

## Overview

**Purpose**: acruntime2mcp は、Amazon Bedrock AgentCore Runtime にデプロイされた MCP サーバーへのプロキシとして機能する stdio ベースの MCP サーバーを提供する。これにより、Claude Desktop、Cursor、VS Code 拡張等の MCP 対応エージェントから、ローカル環境を通じて AgentCore Runtime 上のツールを透過的に利用可能にする。

**Users**: ローカル開発環境から AgentCore Runtime 上の MCP サーバーを利用したい開発者。MCP 対応エージェントを通じて AWS 上の AI エージェントやツールにアクセスしたいユーザー。

**Impact**: 新規プロジェクトとして、ワンバイナリで配布可能な Go 製 CLI ツールを提供し、複雑な設定なしで AgentCore Runtime への接続を実現する。

### Goals
- `acruntime2mcp ARN` の一行で AgentCore Runtime への接続を確立
- AWS 標準認証チェーン（環境変数、~/.aws/credentials、IAM ロール）をサポート
- MCP 公式 Go SDK を使用した標準準拠の MCP サーバー実装
- 適切なエラーハンドリングと診断情報の提供

### Non-Goals
- OAuth 認証（SigV4 認証のみサポート）
- 複数 AgentCore Runtime への同時接続
- WebSocket ベースのリアルタイム通信（初期リリース）
- ツール一覧のキャッシュ機構（将来検討）

## Architecture

### Architecture Pattern & Boundary Map

本設計は Passthrough Proxy パターンを採用する。AgentCore Runtime が MCP プロトコルをネイティブサポートしているため、MCP JSON-RPC メッセージをそのまま転送し、プロトコル変換のオーバーヘッドを排除する。

```mermaid
graph TB
    subgraph Local["ローカル環境"]
        Agent[MCP Client<br>Claude Desktop等]
        Proxy[acruntime2mcp<br>MCP Proxy Server]
    end

    subgraph AWS["AWS Cloud"]
        AGR[AgentCore Runtime<br>MCP Server]
    end

    Agent -->|"stdio<br>MCP JSON-RPC"| Proxy
    Proxy -->|"HTTPS + SigV4<br>InvokeAgentRuntime"| AGR
```

**Architecture Integration**:
- Selected pattern: Passthrough Proxy（MCP メッセージを変換なしで転送）
- Domain/feature boundaries: CLI（引数解析）、Proxy Core（MCP 転送）、AWS Client（認証・API 呼び出し）
- New components rationale: 新規プロジェクトのため、全コンポーネントを新規作成
- Steering compliance: Go 標準パッケージ構成、フラット構造、単一責務の原則に従う

### Technology Stack

| Layer | Choice / Version | Role in Feature | Notes |
|-------|------------------|-----------------|-------|
| Frontend / CLI | Go 1.25.6 | CLI 引数解析、stdio 処理 | aqua で管理 |
| Backend / Services | MCP Go SDK v1.2.0 | MCP サーバー/クライアント実装 | github.com/modelcontextprotocol/go-sdk |
| Backend / Services | aws-sdk-go-v2 (latest) | AgentCore Runtime API 呼び出し | bedrockagentcore パッケージ |
| Infrastructure / Runtime | AWS SigV4 | API 認証 | SDK が自動処理 |

## System Flows

### MCP リクエスト処理フロー

```mermaid
sequenceDiagram
    participant C as MCP Client
    participant P as acruntime2mcp
    participant A as AgentCore Runtime

    C->>P: MCP Request (JSON-RPC via stdio)
    P->>P: Parse JSON-RPC message
    P->>A: InvokeAgentRuntime (SigV4 signed)
    A-->>P: MCP Response (JSON-RPC)
    P-->>C: MCP Response (via stdout)
```

**Key Decisions**:
- MCP JSON-RPC メッセージは変換なしでそのまま転送
- SigV4 署名は aws-sdk-go-v2 が自動処理
- エラー発生時は MCP エラーレスポンスを生成して返却

### 起動シーケンス

```mermaid
sequenceDiagram
    participant U as User
    participant M as main
    participant A as ARN Parser
    participant W as AWS Client
    participant S as MCP Server

    U->>M: acruntime2mcp ARN
    M->>A: Parse ARN
    A-->>M: Region, AccountID, ResourceID
    M->>W: Initialize with region
    W->>W: Load AWS credentials
    alt Credentials not found
        W-->>M: Error
        M-->>U: Exit with error message
    end
    M->>S: Create MCP Server
    S->>S: Run (stdio transport)
    S-->>U: Ready for MCP requests
```

## Requirements Traceability

| Requirement | Summary | Components | Interfaces | Flows |
|-------------|---------|------------|------------|-------|
| 1.1, 1.2, 1.3, 1.4, 1.5 | CLI 起動と ARN 解析 | ARNParser, main | ParseARN | 起動シーケンス |
| 2.1, 2.2, 2.3, 2.4, 2.5, 2.6 | AWS 認証と SigV4 署名 | AWSClientFactory | NewClient | 起動シーケンス |
| 3.1, 3.2, 3.3, 3.4, 3.5 | AgentCore Runtime 接続 | AgentCoreProxy | InvokeRuntime | リクエスト処理フロー |
| 4.1, 4.2, 4.3, 4.4, 4.5, 4.6 | stdio MCP サーバー動作 | ProxyServer | HandleRequest | リクエスト処理フロー |
| 5.1, 5.2, 5.3, 5.4, 5.5 | エラーハンドリングとログ | ErrorHandler | FormatError, LogError | 全フロー |
| 6.1, 6.2, 6.3, 6.4, 6.5 | テスト可能性 | 全コンポーネント（インターフェース設計） | - | - |

## Components and Interfaces

| Component | Domain/Layer | Intent | Req Coverage | Key Dependencies (P0/P1) | Contracts |
|-----------|--------------|--------|--------------|--------------------------|-----------|
| ARNParser | CLI | AgentCore Runtime ARN を解析しリージョン等を抽出 | 1.1-1.5 | - | Service |
| AWSClientFactory | Infrastructure | AWS SDK クライアントを認証情報付きで生成 | 2.1-2.6 | aws-sdk-go-v2 (P0) | Service |
| AgentCoreProxy | Core | MCP リクエストを AgentCore Runtime へ転送 | 3.1-3.5, 4.2-4.3 | bedrockagentcore (P0), AWSClientFactory (P1) | Service |
| ProxyServer | Core | stdio ベース MCP サーバーとして動作 | 4.1, 4.4-4.6 | MCP Go SDK (P0), AgentCoreProxy (P1) | Service |
| ErrorHandler | Utility | エラーメッセージのフォーマットとログ出力 | 5.1-5.5 | - | Service |

### CLI Layer

#### ARNParser

| Field | Detail |
|-------|--------|
| Intent | AgentCore Runtime ARN を解析し、リージョン、アカウント ID、リソース ID を抽出する |
| Requirements | 1.1, 1.2, 1.3, 1.4, 1.5 |

**Responsibilities & Constraints**
- ARN 文字列のバリデーションと解析
- Bedrock AgentCore Runtime ARN フォーマットの検証
- 無効な ARN に対する明確なエラーメッセージ生成

**Dependencies**
- Inbound: main — CLI 引数として ARN を受け取る (P0)
- External: なし

**Contracts**: Service [x]

##### Service Interface
```go
// ARNInfo は解析された ARN の構成要素を保持する
type ARNInfo struct {
    Region     string
    AccountID  string
    ResourceID string
    FullARN    string
}

// ARNParser は AgentCore Runtime ARN を解析する
type ARNParser interface {
    // Parse は ARN 文字列を解析し、構成要素を返す
    // 無効な ARN の場合は error を返す
    Parse(arn string) (ARNInfo, error)
}

// 実装例
type arnParser struct{}

func NewARNParser() ARNParser {
    return &arnParser{}
}
```
- Preconditions: arn は空でない文字列
- Postconditions: 有効な ARN の場合、全フィールドが設定された ARNInfo を返す
- Invariants: ARN フォーマット `arn:aws:bedrock(-agentcore)?:region:account:agent-runtime/resource-id`

**Implementation Notes**
- Integration: 正規表現ベースの ARN パース
- Validation: ARN プレフィックス、サービス名、リージョン形式、アカウント ID 形式を検証
- Risks: AgentCore Runtime の ARN フォーマットが変更される可能性（AWS ドキュメントで最新仕様を確認）

### Infrastructure Layer

#### AWSClientFactory

| Field | Detail |
|-------|--------|
| Intent | AWS SDK クライアントを認証情報付きで生成し、SigV4 署名を自動適用する |
| Requirements | 2.1, 2.2, 2.3, 2.4, 2.5, 2.6 |

**Responsibilities & Constraints**
- AWS デフォルト認証チェーンからの認証情報ロード
- 指定リージョンでの bedrockagentcore クライアント生成
- 認証失敗時の明確なエラー報告

**Dependencies**
- Inbound: main — リージョン情報を受け取る (P0)
- External: aws-sdk-go-v2/config — 認証情報ロード (P0)
- External: aws-sdk-go-v2/service/bedrockagentcore — API クライアント (P0)

**Contracts**: Service [x]

##### Service Interface
```go
import (
    "context"
    "github.com/aws/aws-sdk-go-v2/service/bedrockagentcore"
)

// AWSClientFactory は AWS SDK クライアントを生成する
type AWSClientFactory interface {
    // NewBedrockAgentCoreClient は指定リージョンの AgentCore クライアントを生成する
    // 認証情報が取得できない場合は error を返す
    NewBedrockAgentCoreClient(ctx context.Context, region string) (*bedrockagentcore.Client, error)
}

// 実装例
type awsClientFactory struct{}

func NewAWSClientFactory() AWSClientFactory {
    return &awsClientFactory{}
}
```
- Preconditions: region は有効な AWS リージョン形式
- Postconditions: 認証情報付きの bedrockagentcore.Client を返す
- Invariants: SigV4 署名が自動適用される

**Implementation Notes**
- Integration: config.LoadDefaultConfig() で認証チェーン利用
- Validation: 認証情報取得失敗時に明確なエラーメッセージ
- Risks: 認証情報の優先順位（環境変数 > 設定ファイル > IAM ロール）を理解した上でのエラーメッセージ設計

### Core Layer

#### AgentCoreProxy

| Field | Detail |
|-------|--------|
| Intent | MCP JSON-RPC リクエストを AgentCore Runtime の InvokeAgentRuntime API へ転送し、レスポンスを返却する |
| Requirements | 3.1, 3.2, 3.3, 3.4, 3.5, 4.2, 4.3 |

**Responsibilities & Constraints**
- MCP JSON-RPC メッセージの AgentCore Runtime への転送
- MCP セッション ID の管理（リクエスト間で維持）
- AWS API エラーから MCP エラーレスポンスへの変換
- 接続状態の維持

**Dependencies**
- Inbound: ProxyServer — MCP リクエストを受け取る (P0)
- Outbound: bedrockagentcore.Client — InvokeAgentRuntime 呼び出し (P0)
- Inbound: AWSClientFactory — クライアント取得 (P1)

**Contracts**: Service [x]

##### Service Interface
```go
import (
    "context"
)

// AgentCoreProxy は AgentCore Runtime への MCP リクエスト転送を担当する
type AgentCoreProxy interface {
    // InvokeRuntime は MCP リクエストを AgentCore Runtime へ転送し、レスポンスを返す
    // payload は MCP JSON-RPC メッセージ（バイナリ）
    InvokeRuntime(ctx context.Context, payload []byte) ([]byte, error)

    // Close はプロキシリソースを解放する
    Close() error
}

// AgentCoreProxyConfig はプロキシの設定を保持する
type AgentCoreProxyConfig struct {
    AgentRuntimeARN string
    MCPSessionID    string // 空の場合は自動生成
}

// 実装例
func NewAgentCoreProxy(
    client BedrockAgentCoreClient,
    config AgentCoreProxyConfig,
) AgentCoreProxy {
    // ...
}

// BedrockAgentCoreClient は aws-sdk-go-v2 クライアントのインターフェース（テスト用）
type BedrockAgentCoreClient interface {
    InvokeAgentRuntime(
        ctx context.Context,
        params *bedrockagentcore.InvokeAgentRuntimeInput,
        optFns ...func(*bedrockagentcore.Options),
    ) (*bedrockagentcore.InvokeAgentRuntimeOutput, error)
}
```
- Preconditions: payload は有効な JSON-RPC メッセージ
- Postconditions: AgentCore Runtime からのレスポンスをそのまま返す
- Invariants: MCP セッション ID はリクエスト間で一貫性を維持

**Implementation Notes**
- Integration: InvokeAgentRuntime API の McpSessionId ヘッダーでセッション管理
- Validation: AWS API エラーコード（403, 404, 429 等）に応じた MCP エラーレスポンス生成
- Risks: ストリーミングレスポンスの対応は初期リリースでは同期処理、将来対応

#### ProxyServer

| Field | Detail |
|-------|--------|
| Intent | stdio トランスポートを使用して MCP サーバーとして動作し、リクエストを AgentCoreProxy へ委譲する |
| Requirements | 4.1, 4.4, 4.5, 4.6 |

**Responsibilities & Constraints**
- MCP Go SDK を使用した stdio ベースサーバー実装
- 全 MCP メソッド（tools/list, tools/call 等）の AgentCore Runtime への転送
- EOF 受信時のグレースフルシャットダウン
- MCP プロトコルエラーの適切なハンドリング

**Dependencies**
- Inbound: main — サーバー起動 (P0)
- Outbound: AgentCoreProxy — リクエスト転送 (P0)
- External: MCP Go SDK — mcp.Server, StdioTransport (P0)

**Contracts**: Service [x]

##### Service Interface
```go
import (
    "context"
)

// ProxyServer は stdio ベースの MCP プロキシサーバー
type ProxyServer interface {
    // Run はサーバーを起動し、停止まで待機する
    // ctx がキャンセルされるか EOF を受信するまでブロックする
    Run(ctx context.Context) error
}

// ProxyServerConfig はサーバーの設定を保持する
type ProxyServerConfig struct {
    Name    string // サーバー名（MCP initialize レスポンス用）
    Version string // バージョン（MCP initialize レスポンス用）
}

// 実装例
func NewProxyServer(
    proxy AgentCoreProxy,
    config ProxyServerConfig,
) ProxyServer {
    // ...
}
```
- Preconditions: proxy は初期化済み
- Postconditions: stdin から EOF を受信するか ctx がキャンセルされるまで動作
- Invariants: 全 MCP リクエストを AgentCoreProxy へ転送

**Implementation Notes**
- Integration: mcp.NewServer() + StdioTransport で stdio 通信
- Validation: JSON-RPC パースエラー時は MCP 標準エラーレスポンス（-32700 Parse error）
- Risks: MCP SDK のバージョン互換性（v1.2.0 固定で安定性確保）

### Utility Layer

#### ErrorHandler

| Field | Detail |
|-------|--------|
| Intent | エラーメッセージのフォーマット、タイムスタンプ付きログ出力、MCP エラーレスポンス生成を担当する |
| Requirements | 5.1, 5.2, 5.3, 5.4, 5.5 |

**Responsibilities & Constraints**
- エラーメッセージへのタイムスタンプと発生箇所情報の付加
- 標準エラー出力へのログ出力
- MCP プロトコル準拠のエラーレスポンス生成
- パニック防止の recover 処理

**Dependencies**
- Inbound: 全コンポーネント — エラーハンドリング (P1)
- External: なし

**Contracts**: Service [x]

##### Service Interface
```go
import (
    "github.com/modelcontextprotocol/go-sdk/mcp"
)

// MCPErrorCode は MCP 標準エラーコード
type MCPErrorCode int

const (
    MCPErrorParseError     MCPErrorCode = -32700
    MCPErrorInvalidRequest MCPErrorCode = -32600
    MCPErrorMethodNotFound MCPErrorCode = -32601
    MCPErrorInvalidParams  MCPErrorCode = -32602
    MCPErrorInternal       MCPErrorCode = -32603
)

// ErrorHandler はエラーハンドリングユーティリティ
type ErrorHandler interface {
    // LogError はタイムスタンプ付きでエラーを stderr に出力する
    LogError(location string, err error)

    // FormatMCPError は MCP 準拠のエラーレスポンスを生成する
    FormatMCPError(code MCPErrorCode, message string, data any) *mcp.JSONRPCError

    // WrapPanic は関数実行中のパニックをキャッチし、エラーとして返す
    WrapPanic(fn func() error) (err error)
}

// 実装例
func NewErrorHandler() ErrorHandler {
    return &errorHandler{}
}
```
- Preconditions: なし
- Postconditions: エラーは stderr に出力、MCP エラーは JSON-RPC 形式
- Invariants: タイムスタンプは RFC3339 形式

**Implementation Notes**
- Integration: log パッケージによる stderr 出力
- Validation: AWS エラー → MCP エラーコードのマッピング（403 → InvalidRequest, 404 → MethodNotFound 等）
- Risks: エラーメッセージに機密情報（認証情報等）を含めない

## Data Models

### Domain Model

本機能は状態を持たないプロキシパターンのため、永続的なデータモデルは存在しない。主要なデータ構造は以下の通り。

**Value Objects**:
- `ARNInfo`: 解析された ARN の構成要素（Region, AccountID, ResourceID, FullARN）
- `AgentCoreProxyConfig`: プロキシ設定（AgentRuntimeARN, MCPSessionID）
- `ProxyServerConfig`: サーバー設定（Name, Version）

**Domain Events**:
- なし（ステートレス処理）

**Business Rules & Invariants**:
- ARN は Bedrock AgentCore Runtime 形式に準拠すること
- MCP セッション ID はリクエスト間で一貫していること

### Data Contracts & Integration

**API Data Transfer**:
- Request: MCP JSON-RPC メッセージ（stdin からバイナリとして受信）
- Response: MCP JSON-RPC メッセージ（stdout へバイナリとして出力）
- Serialization: JSON（MCP 標準）

**InvokeAgentRuntime API**:
- Request Headers: `Mcp-Session-Id`, `Mcp-Protocol-Version`, `Content-Type: application/json`
- Request Body: MCP JSON-RPC メッセージ（バイナリ）
- Response: MCP JSON-RPC メッセージまたはストリーミングイベント

## Error Handling

### Error Strategy
エラーは発生箇所で捕捉し、stderr へログ出力後、MCP プロトコル準拠のエラーレスポンスとして返却する。致命的エラー（認証失敗、無効な ARN）は即座にプロセス終了する。

### Error Categories and Responses

**User Errors (起動時)**:
- 引数不足 → 使用方法表示して終了 (exit 1)
- 無効な ARN → エラーメッセージ表示して終了 (exit 1)

**Authentication Errors**:
- 認証情報なし → 認証エラーメッセージ表示して終了 (exit 1)
- 403 Forbidden → stderr にログ後、MCP エラーレスポンス (-32600 InvalidRequest)

**Network/API Errors**:
- 接続失敗 → stderr にログ後、MCP エラーレスポンス (-32603 Internal)
- タイムアウト → stderr にログ後、MCP エラーレスポンス (-32603 Internal)
- 429 Throttling → stderr にログ後、MCP エラーレスポンス (-32603 Internal)

**Protocol Errors**:
- JSON パースエラー → MCP エラーレスポンス (-32700 Parse error)
- 無効なメソッド → MCP エラーレスポンス (-32601 Method not found)

### Monitoring
- 全エラーは stderr へタイムスタンプ付きで出力
- エラーメッセージには発生箇所（コンポーネント名、関数名）を含める

## Testing Strategy

### Unit Tests
- **ARNParser.Parse**: 有効/無効な ARN パターンのテスト
- **ErrorHandler.FormatMCPError**: エラーコードとメッセージのフォーマット検証
- **ErrorHandler.WrapPanic**: パニック捕捉のテスト

### Integration Tests
- **AWSClientFactory + AgentCoreProxy**: モック AWS クライアントを使用したリクエスト転送テスト
- **ProxyServer + AgentCoreProxy**: モックプロキシを使用した MCP リクエスト/レスポンスフロー
- **JSON-RPC シリアライズ/デシリアライズ**: 各種 MCP メッセージタイプの処理

### E2E Tests（手動/CI）
- **正常フロー**: ARN 指定 → 起動 → tools/list → tools/call → 終了
- **エラーフロー**: 無効 ARN、認証失敗、ネットワークエラーのシナリオ

### Mock Strategy
- `BedrockAgentCoreClient` インターフェースでモック可能な設計
- `AgentCoreProxy` インターフェースで ProxyServer のテスト時にモック使用
- テスト用 InMemoryTransport（MCP SDK 提供）でエンドツーエンドテスト

## Security Considerations

- **認証情報の保護**: AWS 認証情報はログに出力しない
- **エラーメッセージ**: 詳細な内部情報（スタックトレース等）は stderr のみ、MCP レスポンスには含めない
- **入力検証**: ARN フォーマットを厳密に検証し、インジェクション攻撃を防止
- **SigV4 署名**: AWS SDK が自動処理、手動実装による脆弱性リスクを排除
