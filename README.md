# acruntime2mcp

Amazon Bedrock AgentCore Runtime にデプロイされた MCP サーバーへ、stdio 経由で接続するプロキシです。

## 機能

- AgentCore Runtime へのリクエスト転送（SigV4 認証）
- 起動時ハンドシェイク（initialize）による疎通確認
- event-stream 応答の自動展開
- endpoint ARN / endpoint 名の指定に対応

## ビルド

```bash
go build -o acruntime2mcp .
```

## 使い方

### Runtime ARN を指定する

```bash
./acruntime2mcp arn:aws:bedrock-agentcore:ap-northeast-1:123456789012:runtime/my-runtime
```

### Runtime endpoint ARN を指定する（推奨）

```bash
./acruntime2mcp arn:aws:bedrock-agentcore:ap-northeast-1:123456789012:runtime/my-runtime/runtime-endpoint/dev
```

### endpoint 名を明示する

```bash
./acruntime2mcp --endpoint-name dev arn:aws:bedrock-agentcore:ap-northeast-1:123456789012:runtime/my-runtime
```

## オプション

- `--endpoint-arn` : runtime endpoint ARN を指定（内部で runtime ARN と endpoint 名に分解）
- `--endpoint-name` : endpoint 名を指定（Qualifier に使用）
- `-h`, `--help` : ヘルプ表示

## 実行の流れ

1. 起動時に AgentCore Runtime の `initialize` を実行し疎通確認
2. 成功後に stdio 受付を開始
3. `tools/list` などの応答が event-stream の場合は JSON に変換して返却

## テスト

```bash
go test ./...
```

### 実環境の endpoint で統合テスト

```bash
AGENTCORE_ENDPOINT_ARN=arn:aws:bedrock-agentcore:ap-northeast-1:123456789012:runtime/my-runtime/runtime-endpoint/dev \
AWS_REGION=ap-northeast-1 \
go test -run TestEndpointQualifiedInitializeAndToolsList -v
```
