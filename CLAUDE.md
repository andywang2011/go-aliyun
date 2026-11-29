# go-aliyun AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-aliyun`：阿里云 **Green 内容安全**（文本 / 图片反垃圾）可测客户端。
- **与 Ant 支付宝无关**（支付见 [go-alipay](../go-alipay/)）；勿混淆 SDK、签名或文档。
- 依赖 **go-httplib**（出站 HTTP）、**go-logging**（经 httplib 间接）；改 httplib 行为前先评估本库。
- 已发布 v0.2.1。

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API 概览（详见 doc.go / README）

| 入口 | 说明 |
|---|---|
| `NewClient(cfg) (API, error)` | 校验 `Config` 后返回 `API` |
| `NewGreenAPI(cfg) (API, error)` | Wire 友好别名，无效配置返回 `error` 而非 nil API |
| `CheckText(ctx, content)` | `POST /green/text/scan`，场景 `antispam` |
| `CheckImage(ctx, imageURL)` | `POST /green/image/scan`，场景 `antispam` |
| `sign.go` | ACS **HMAC-SHA1** 签名头（JSON POST） |
| `task.go` / `errors.go` | 请求体、`GreenResp`、成功码 `GreenSuccessCode` |

测试：`Config.Host` 指向 `httptest` 即可 mock Green，无需真网。

## 设计约束（doc.go 为事实源）

- 调用方注入 `Config`（`Host`、AccessKey、超时）；无 viper / 不读环境变量 / 无 `Fatal` / 无单例。
- `CheckText` / `CheckImage` 带 `context.Context`；密钥禁入日志/错误明文。
- 默认 `Host`：`DefaultGreenHost`（上海 Green 端点）；应用层映射配置键。

## 改库规则

- 公共 API 或签名/路径语义破坏性变更 → CHANGELOG + major；行为变更 → CHANGELOG + 提醒人打 tag；不碰应用侧 go.mod、不加 replace。
- 测试：httptest 校验 Authorization、路径与 JSON；`sign_test` / `edge_test` 覆盖签名与边界。
- README 仅四段；Quick start 与 `example_test.go` 逐字一致；导出标识符英文 godoc。

## 文档索引

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · [examples/](examples/) · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)