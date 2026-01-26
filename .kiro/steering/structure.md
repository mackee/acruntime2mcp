# Project Structure

## Organization Philosophy

シンプルなフラット構造。小規模な CLI アプリケーションとして、過度なディレクトリ分割を避け、Go の標準的なプロジェクトレイアウトに従う。

## Directory Patterns

### Root Level
**Location**: `/`
**Purpose**: メインアプリケーションコード、設定ファイル
**Example**: `main.go`, `go.mod`, `aqua.yaml`

### Internal Packages（必要に応じて）
**Location**: `/internal/`
**Purpose**: 再利用を想定しない内部実装
**Example**: プロキシロジック、AWS クライアントラッパー

## Naming Conventions

- **Files**: snake_case（Go 標準）
  - 例: `proxy_handler.go`, `sigv4_client.go`
- **Packages**: 小文字、短い名前
  - 例: `proxy`, `auth`, `transport`
- **Functions/Types**: PascalCase（エクスポート）、camelCase（非エクスポート）
  - 例: `ProxyServer`, `handleRequest`

## Import Organization

```go
import (
    // 標準ライブラリ
    "context"
    "fmt"
    "os"

    // サードパーティ
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/modelcontextprotocol/go-sdk/mcp"

    // ローカルパッケージ
    "github.com/mackee/mcp-proxy-for-agentcore-runtime/internal/proxy"
)
```

**Import 順序**:
1. 標準ライブラリ
2. サードパーティライブラリ
3. ローカルパッケージ

各グループは空行で区切る。

## Code Organization Principles

- **単一責務**: 各パッケージは一つの責務を持つ
- **依存方向**: 外部から内部への一方向依存（internal パッケージは外部に公開しない）
- **main パッケージ**: エントリーポイントと CLI 引数処理のみ、ビジネスロジックは含めない

---
_Document patterns, not file trees. New files following patterns shouldn't require updates_
