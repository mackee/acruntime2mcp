# Research & Design Decisions

## Summary
- **Feature**: `agentcore-runtime-connection`
- **Discovery Scope**: New Feature (greenfield) - Full Discovery
- **Key Findings**:
  - AgentCore Runtime は MCP プロトコルをネイティブサポートし、InvokeAgentRuntime API で MCP JSON-RPC メッセージをパススルー
  - MCP 公式 Go SDK v1.2.0 は StdioTransport と Client/Server パターンを提供
  - aws-sdk-go-v2/service/bedrockagentcore パッケージで SigV4 認証付き API 呼び出しが可能

## Research Log

### AgentCore Runtime MCP プロトコルサポート
- **Context**: AgentCore Runtime への MCP リクエスト転送方法の調査
- **Sources Consulted**:
  - [MCP protocol contract - Amazon Bedrock AgentCore](https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/runtime-mcp-protocol-contract.html)
  - [InvokeAgentRuntime API Reference](https://docs.aws.amazon.com/bedrock-agentcore/latest/APIReference/API_InvokeAgentRuntime.html)
  - [Deploy MCP servers in AgentCore Runtime](https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/runtime-mcp.html)
- **Findings**:
  - InvokeAgentRuntime API は MCP JSON-RPC メッセージを payload としてパススルー
  - `Mcp-Session-Id` ヘッダーでセッション管理（プラットフォームが自動挿入）
  - `Mcp-Protocol-Version` ヘッダーでプロトコルバージョン指定
  - レスポンスは `application/json` または `text/event-stream` 形式
  - ストリーミングレスポンスに対応
- **Implications**:
  - 複雑なプロトコル変換不要、JSON-RPC メッセージをそのまま転送
  - セッション ID の管理は必須（リクエスト間で維持）
  - ストリーミング対応で長時間処理やプログレス通知が可能

### MCP Go SDK アーキテクチャ
- **Context**: stdio ベース MCP サーバーの実装方法調査
- **Sources Consulted**:
  - [MCP Go SDK - GitHub](https://github.com/modelcontextprotocol/go-sdk)
  - [mcp package - Go Packages](https://pkg.go.dev/github.com/modelcontextprotocol/go-sdk/mcp)
- **Findings**:
  - `mcp.NewServer()` でサーバーインスタンス作成
  - `mcp.StdioTransport{}` で標準入出力トランスポート
  - `server.Run(ctx, transport)` でサーバー起動（ブロッキング）
  - `mcp.NewClient()` と `client.Connect()` でリモートサーバー接続
  - `ClientSession.CallTool()`, `ListTools()` などでリモート操作
  - 自動 JSON Schema 推論による型安全なツール定義
- **Implications**:
  - プロキシパターン: ローカル Server + リモート Client の組み合わせ
  - ツール一覧は AgentCore Runtime から動的取得してローカルに公開
  - リクエストをそのまま AgentCore Runtime へ転送、レスポンスを返却

### aws-sdk-go-v2 bedrockagentcore パッケージ
- **Context**: AWS SDK での AgentCore Runtime API 呼び出し方法
- **Sources Consulted**:
  - [bedrockagentcore package - Go Packages](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/service/bedrockagentcore)
  - [AWS SDK for Go v2 - SigV4 signing](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/aws/signer/v4)
- **Findings**:
  - `bedrockagentcore.NewFromConfig(cfg)` でクライアント作成
  - `InvokeAgentRuntime()` で MCP メッセージ送信
  - `InvokeAgentRuntimeInput` に `McpSessionId`, `McpProtocolVersion` フィールド
  - `config.LoadDefaultConfig()` でデフォルト認証チェーン（環境変数、~/.aws/credentials、IAM ロール）
  - SigV4 署名は SDK が自動処理
- **Implications**:
  - aws-sdk-go-v2 の bedrockagentcore パッケージを直接使用
  - 認証は SDK のデフォルト認証チェーンに委譲
  - MCP セッション ID は Go SDK から取得して AWS SDK に渡す

### ARN フォーマットと解析
- **Context**: Bedrock AgentCore Runtime ARN の構造
- **Sources Consulted**:
  - [AWS Resource Names (ARNs) - AWS General Reference](https://docs.aws.amazon.com/general/latest/gr/aws-arns-and-namespaces.html)
- **Findings**:
  - 想定フォーマット: `arn:aws:bedrock:region:account-id:agent-runtime/resource-id`
  - または `arn:aws:bedrock-agentcore:region:account-id:runtime/resource-id`
  - リージョン、アカウント ID、リソース ID を抽出可能
- **Implications**:
  - ARN パーサーを実装し、リージョン抽出で AWS SDK 設定に使用
  - 無効な ARN は早期にエラー終了

## Architecture Pattern Evaluation

| Option | Description | Strengths | Risks / Limitations | Notes |
|--------|-------------|-----------|---------------------|-------|
| Passthrough Proxy | MCP メッセージをそのまま転送 | シンプル、低遅延、SDK 互換性維持 | ツール一覧キャッシュなし | 採用 |
| Caching Proxy | ツール一覧をキャッシュ | レスポンス高速化 | キャッシュ無効化が複雑 | 将来検討 |
| Protocol Translator | MCP から独自形式に変換 | カスタマイズ可能 | 複雑性増大、互換性リスク | 不採用 |

**選択**: Passthrough Proxy パターン。AgentCore Runtime が MCP をネイティブサポートしているため、メッセージ変換は不要。

## Design Decisions

### Decision: MCP メッセージ転送方式
- **Context**: ローカル MCP リクエストを AgentCore Runtime へどう転送するか
- **Alternatives Considered**:
  1. aws-sdk-go-v2 InvokeAgentRuntime API 使用
  2. HTTP クライアント + SigV4 署名で直接 API 呼び出し
  3. WebSocket 接続（InvokeAgentRuntimeWithWebSocketStream）
- **Selected Approach**: aws-sdk-go-v2 InvokeAgentRuntime API 使用
- **Rationale**: SDK が SigV4 署名、リトライ、エラーハンドリングを提供。公式サポートで将来の API 変更にも対応。
- **Trade-offs**: SDK 依存が増えるが、認証の複雑性を回避
- **Follow-up**: ストリーミングレスポンスの SDK サポート状況を実装時に確認

### Decision: ツール動的登録
- **Context**: AgentCore Runtime 上のツールをローカル MCP サーバーにどう公開するか
- **Alternatives Considered**:
  1. 起動時に一度だけ取得
  2. リクエストごとに取得
  3. 定期的にポーリング
- **Selected Approach**: 起動時に一度取得 + tools/list リクエスト時にリフレッシュ
- **Rationale**: 起動時取得で初期応答高速化、リスト要求時に最新化
- **Trade-offs**: 動的追加されたツールは再取得まで反映されない
- **Follow-up**: 必要に応じてキャッシュ TTL 導入を検討

### Decision: エラーハンドリング戦略
- **Context**: AWS API エラー、MCP プロトコルエラー、ネットワークエラーの処理
- **Alternatives Considered**:
  1. すべてのエラーを即座に返却
  2. 一部のエラーでリトライ
  3. エラーを MCP エラーレスポンスに変換
- **Selected Approach**: AWS/ネットワークエラーは stderr 出力後に MCP エラーレスポンスを返却
- **Rationale**: MCP クライアント（Claude Desktop 等）が正常にエラーを認識可能
- **Trade-offs**: 詳細なエラー情報は stderr のみ
- **Follow-up**: ログレベル設定の導入を検討

## Risks & Mitigations
- **Risk 1**: AgentCore Runtime API の仕様変更 - aws-sdk-go-v2 の更新で対応
- **Risk 2**: MCP SDK のバージョン互換性 - go.mod でバージョン固定、テストで互換性確認
- **Risk 3**: ストリーミングレスポンスの複雑性 - 初期実装は同期処理、必要に応じてストリーミング対応

## References
- [Amazon Bedrock AgentCore - AWS](https://aws.amazon.com/bedrock/agentcore/)
- [InvokeAgentRuntime API Reference](https://docs.aws.amazon.com/bedrock-agentcore/latest/APIReference/API_InvokeAgentRuntime.html)
- [MCP protocol contract - Amazon Bedrock AgentCore](https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/runtime-mcp-protocol-contract.html)
- [MCP Go SDK - GitHub](https://github.com/modelcontextprotocol/go-sdk)
- [mcp package - Go Packages](https://pkg.go.dev/github.com/modelcontextprotocol/go-sdk/mcp)
- [bedrockagentcore package - Go Packages](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/service/bedrockagentcore)
