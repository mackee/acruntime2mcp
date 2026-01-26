# Research & Design Decisions

---
**Purpose**: Capture discovery findings, architectural investigations, and rationale that inform the technical design.

**Usage**:
- Log research activities and outcomes during the discovery phase.
- Document design decision trade-offs that are too detailed for `design.md`.
- Provide references and evidence for future audits or reuse.
---

## Summary
- **Feature**: `startup-capabilities-handshake`
- **Discovery Scope**: Extension
- **Key Findings**:
  - MCP の初期化は `initialize` で能力交換を行い、完了後に `notifications/initialized` を送るライフサイクルとして定義されている。
  - AgentCore Runtime への呼び出しは `InvokeAgentRuntime` にバイナリ payload を渡し、MCP セッション ID とプロトコルバージョンを指定可能。
  - MCP Go SDK には initialize の型定義があり、要求/応答の型安全な表現が可能。

## Research Log

### MCP 初期化ハンドシェイク仕様
- **Context**: 起動時に capabilities を取得するための標準リクエスト形式を確認
- **Sources Consulted**: 
  - https://modelcontextprotocol.io/specification/2024-11-05/basic/lifecycle/
  - https://modelcontextprotocol.io/docs/learn/architecture
- **Findings**:
  - initialize はセッションの最初のリクエストであり、クライアント能力・実装情報・プロトコルバージョンを送る
  - サーバは capabilities と serverInfo を返す
  - 初期化完了後に `notifications/initialized` を送る
- **Implications**: 起動時の疎通確認は initialize → initialized の順で構成し、同一 MCP セッションで最初に送る必要がある

### AgentCore Runtime 呼び出しインターフェース
- **Context**: capabilities 取得のためにどの API を使うか確認
- **Sources Consulted**:
  - https://docs.aws.amazon.com/bedrock-agentcore/latest/APIReference/API_InvokeAgentRuntime.html
  - https://docs.aws.amazon.com/cli/latest/reference/bedrock-agentcore/invoke-agent-runtime.html
- **Findings**:
  - InvokeAgentRuntime は AgentCore Runtime ARN とバイナリ payload を受け取る
  - MCP セッション ID と MCP プロトコルバージョンを指定できる
- **Implications**: 既存の `InvokeRuntime` を利用して MCP initialize payload を送信し、同一セッション ID で継続利用する設計が自然

### MCP Go SDK 型定義
- **Context**: 型安全な initialize 表現の検討
- **Sources Consulted**:
  - https://pkg.go.dev/github.com/modelcontextprotocol/go-sdk/mcp
- **Findings**:
  - InitializeParams / InitializeResult の型が提供されている
- **Implications**: 内部表現に SDK 型を使うか、同等の内部構造体を定義するかを選択できる

## Architecture Pattern Evaluation

| Option | Description | Strengths | Risks / Limitations | Notes |
|--------|-------------|-----------|---------------------|-------|
| 起動時プリフライト | 起動直後に initialize を送信し疎通確認完了まで待機 | 失敗を早期に検知、要求 1.3 を満たしやすい | 起動遅延が増える | 要件に合致し最小変更で実現可能 |
| 初回要求時の遅延ハンドシェイク | 最初の MCP 要求時に initialize を送信 | 起動は速い | 要求 1.3 を満たすためのゲートが複雑化 | 要件に不一致の可能性 |

## Design Decisions

### Decision: 起動時プリフライトで initialize を実行
- **Context**: 起動時疎通確認が必須で、未完了時は要求を受け付けない
- **Alternatives Considered**:
  1. 起動時プリフライト
  2. 初回要求時の遅延ハンドシェイク
- **Selected Approach**: 起動直後に initialize を送信し、成功後に stdio 受付を開始する
- **Rationale**: 要件 1.1/1.2/1.3/1.4 を単純に満たせる
- **Trade-offs**: 起動時の待機時間が増える
- **Follow-up**: 将来的にタイムアウトやリトライ方針の具体化が必要

### Decision: MCP セッション ID をハンドシェイクと通常要求で共有
- **Context**: MCP の初期化はセッション先頭で実施される必要がある
- **Alternatives Considered**:
  1. 同一セッションを共有
  2. ハンドシェイク専用セッションを別に作る
- **Selected Approach**: 既存セッション ID を使って initialize を送信
- **Rationale**: MCP ライフサイクルに整合し、追加状態管理が不要
- **Trade-offs**: 失敗時はセッション自体を破棄し再生成が必要
- **Follow-up**: 失敗時のセッション再生成方針を実装時に確認

## Risks & Mitigations
- 起動時の外部依存により遅延が発生 — タイムアウトと明示的な進捗表示で影響を抑える
- MCP バージョン不一致 — プロトコルバージョンの整合性確認を追加
- 空レスポンス／不正レスポンス — 検証に失敗したら即エラー終了

## References
- https://modelcontextprotocol.io/specification/2024-11-05/basic/lifecycle/
- https://modelcontextprotocol.io/docs/learn/architecture
- https://docs.aws.amazon.com/bedrock-agentcore/latest/APIReference/API_InvokeAgentRuntime.html
- https://docs.aws.amazon.com/cli/latest/reference/bedrock-agentcore/invoke-agent-runtime.html
- https://pkg.go.dev/github.com/modelcontextprotocol/go-sdk/mcp
