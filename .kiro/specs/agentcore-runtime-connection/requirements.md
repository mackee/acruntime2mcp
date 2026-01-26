# Requirements Document

## Introduction

本ドキュメントは、acruntime2mcp の AgentCore Runtime 接続機能に関する要件を定義する。この機能は、コマンドライン引数として指定された ARN を用いて Bedrock AgentCore Runtime へ SigV4 認証付きで接続し、stdio ベースの MCP サーバーとして動作することで、ローカルエージェントから AgentCore Runtime 上の MCP サーバーへ透過的にアクセスすることを可能にする。

## Requirements

### Requirement 1: CLI 起動と ARN 解析

**Objective:** 開発者として、`acruntime2mcp ARN` というシンプルなコマンドで MCP プロキシサーバーを起動したい。これにより、複雑な設定なしで AgentCore Runtime への接続を開始できる。

#### Acceptance Criteria

1. When ユーザーが `acruntime2mcp ARN` を実行した場合, the acruntime2mcp shall ARN を解析して接続先の AgentCore Runtime Endpoint を特定する
2. When 有効な AgentCore Runtime ARN が指定された場合, the acruntime2mcp shall リージョン、アカウント ID、リソース ID を正しく抽出する
3. If 引数が指定されていない場合, the acruntime2mcp shall 使用方法を表示して終了する
4. If 無効な ARN フォーマットが指定された場合, the acruntime2mcp shall エラーメッセージを表示して終了する
5. The acruntime2mcp shall Bedrock AgentCore Runtime の ARN フォーマット（`arn:aws:bedrock:region:account:agent-runtime/resource-id`）を受け付ける

### Requirement 2: AWS 認証と SigV4 署名

**Objective:** 開発者として、既存の AWS 認証情報を用いて安全に AgentCore Runtime へ接続したい。これにより、追加の認証設定なしでセキュアな接続を確立できる。

#### Acceptance Criteria

1. When acruntime2mcp が起動した場合, the acruntime2mcp shall aws-sdk-go-v2 のデフォルト認証チェーンを用いて AWS 認証情報をロードする
2. When AgentCore Runtime へリクエストを送信する場合, the acruntime2mcp shall SigV4 署名をリクエストに付与する
3. The acruntime2mcp shall 環境変数（AWS_ACCESS_KEY_ID、AWS_SECRET_ACCESS_KEY）からの認証情報取得をサポートする
4. The acruntime2mcp shall ~/.aws/credentials ファイルからの認証情報取得をサポートする
5. The acruntime2mcp shall IAM ロール（EC2 インスタンスプロファイル等）からの認証情報取得をサポートする
6. If AWS 認証情報が取得できない場合, the acruntime2mcp shall 認証エラーメッセージを表示して終了する

### Requirement 3: AgentCore Runtime 接続

**Objective:** 開発者として、AgentCore Runtime への安定した接続を確立したい。これにより、MCP リクエストを確実にランタイムへ転送できる。

#### Acceptance Criteria

1. When 有効な ARN と認証情報が準備できた場合, the acruntime2mcp shall AgentCore Runtime Endpoint への接続を確立する
2. When 接続が確立された場合, the acruntime2mcp shall 接続状態を維持して MCP リクエストの転送に備える
3. If AgentCore Runtime Endpoint への接続が失敗した場合, the acruntime2mcp shall エラーメッセージを表示して終了する
4. If ネットワークエラーが発生した場合, the acruntime2mcp shall 適切なエラーメッセージを表示する
5. If 認証が拒否された場合（403 Forbidden）, the acruntime2mcp shall 認証エラーであることを明示したメッセージを表示する

### Requirement 4: stdio ベース MCP サーバー動作

**Objective:** MCP 対応エージェントの利用者として、標準入出力を介して MCP プロトコルで通信したい。これにより、Claude Desktop や VS Code 拡張等の既存ツールから透過的に AgentCore Runtime を利用できる。

#### Acceptance Criteria

1. When acruntime2mcp が起動した場合, the acruntime2mcp shall 標準入力から MCP リクエストを受信できる状態になる
2. When 標準入力から MCP リクエストを受信した場合, the acruntime2mcp shall リクエストを AgentCore Runtime へ転送する
3. When AgentCore Runtime からレスポンスを受信した場合, the acruntime2mcp shall レスポンスを標準出力に出力する
4. The acruntime2mcp shall MCP 公式 Go SDK を使用して MCP プロトコルを実装する
5. While MCP セッションがアクティブな間, the acruntime2mcp shall 継続的にリクエスト/レスポンスを処理する
6. When EOF を受信した場合, the acruntime2mcp shall グレースフルにシャットダウンする

### Requirement 5: エラーハンドリングとログ出力

**Objective:** 開発者として、問題発生時に原因を特定できる情報を得たい。これにより、トラブルシューティングを効率的に行える。

#### Acceptance Criteria

1. If AgentCore Runtime との通信中にエラーが発生した場合, the acruntime2mcp shall エラー内容を標準エラー出力に出力する
2. If MCP プロトコルのパースエラーが発生した場合, the acruntime2mcp shall 無効なリクエストであることを示すエラーレスポンスを返す
3. The acruntime2mcp shall エラーメッセージにタイムスタンプと発生箇所の情報を含める
4. If 予期しないエラーが発生した場合, the acruntime2mcp shall パニックせずにエラーを適切にハンドリングする
5. The acruntime2mcp shall MCP エラーレスポンスを MCP プロトコルに準拠した形式で返す

### Requirement 6: テスト可能性

**Objective:** 開発者として、接続から MCP 操作までの一連のフローをテストしたい。これにより、リリース前に品質を保証できる。

#### Acceptance Criteria

1. The acruntime2mcp shall ARN 解析ロジックに対するユニットテストを実行可能にする
2. The acruntime2mcp shall AWS 認証ロジックをモック可能な設計にする
3. The acruntime2mcp shall AgentCore Runtime 接続をモック可能な設計にする
4. The acruntime2mcp shall MCP リクエスト/レスポンスのシリアライズ/デシリアライズに対するテストを実行可能にする
5. When テストを実行する場合, the acruntime2mcp shall 外部依存（AWS、ネットワーク）なしでコアロジックをテストできる
