# Technology Stack

## Architecture

シングルバイナリの CLI アプリケーション。stdio ベースの MCP サーバーとして動作し、リクエストを AgentCore Runtime へ SigV4 認証付きで転送するプロキシパターンを採用。

## Core Technologies

- **Language**: Go 1.25.6
- **MCP SDK**: github.com/modelcontextprotocol/go-sdk v1.2.0
- **AWS SDK**: aws-sdk-go-v2（SigV4 認証、AgentCore Runtime アクセス用）
- **Tool Management**: aqua（Go、gopls のバージョン管理）

## Key Libraries

| ライブラリ | 用途 |
|-----------|------|
| go-sdk (MCP) | MCP サーバー実装、stdio トランスポート |
| aws-sdk-go-v2 | AWS 認証、AgentCore Runtime API 呼び出し |

## Development Standards

### Code Quality
- Go 標準フォーマッタ（gofmt）によるコード整形
- gopls による静的解析と補完

### Error Handling
- Go 標準のエラーハンドリングパターン（error 返却）
- AWS API エラーの適切なラップと伝播

### Testing
- Go 標準テストフレームワーク（testing パッケージ）
- テーブル駆動テスト

## Development Environment

### Required Tools
- Go 1.25.6+（aqua で管理）
- aqua（CLI バージョンマネージャ）
- AWS 認証情報（環境変数、~/.aws/credentials、または IAM ロール）

### Common Commands
```bash
# Build: ワンバイナリをビルド
go build -o acruntime2mcp .

# Run: ARN を指定して起動
./acruntime2mcp arn:aws:bedrock:region:account:agent-runtime/xxx

# Test: テスト実行
go test ./...
```

## Key Technical Decisions

| 決定 | 理由 |
|------|------|
| Go 採用 | ワンバイナリ配布、クロスプラットフォーム対応、パフォーマンス |
| MCP 公式 Go SDK | 標準準拠、メンテナンス性 |
| aws-sdk-go-v2 | SigV4 署名、AgentCore Runtime API の公式サポート |
| stdio トランスポート | エージェントとの標準的な統合方式 |

---
_Document standards and patterns, not every dependency_
