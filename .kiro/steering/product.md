# Product Overview

acruntime2mcp は、Amazon Bedrock AgentCore Runtime にデプロイされた MCP サーバーへのプロキシとして機能するローカル MCP サーバーである。

## Core Capabilities

- **AgentCore Runtime プロキシ**: Bedrock AgentCore Runtime 上の MCP サーバーへ SigV4 認証付きでリクエストを転送
- **stdio ベース MCP サーバー**: ローカルエージェントから標準入出力経由でアクセス可能な MCP サーバーとして動作
- **ワンバイナリ配布**: Go で実装されたシングルバイナリとして配布、依存関係なしで実行可能

## Target Use Cases

- ローカル開発環境から AgentCore Runtime 上の MCP サーバーへ透過的にアクセス
- MCP 対応エージェント（Claude Desktop、VS Code 拡張等）から AgentCore Runtime リソースを利用
- AWS 認証情報を用いた安全な MCP サーバー接続

## Value Proposition

- **シンプルな統合**: `acruntime2mcp ARN` の一行で AgentCore Runtime への接続を確立
- **mcp-proxy-for-aws との差別化**: Bedrock AgentCore Runtime 専用設計、Go によるワンバイナリ実装
- **標準準拠**: MCP 公式 Go SDK を使用した互換性の高い実装

---
_Focus on patterns and purpose, not exhaustive feature lists_
