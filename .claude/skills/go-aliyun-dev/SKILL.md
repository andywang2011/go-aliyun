---
name: go-aliyun-dev
description: >-
  Modify, extend, or fix the go-aliyun library (Alibaba Cloud Green content
  moderation: text/image antispam, ACS HMAC-SHA1). Use when the user asks to
  change go-aliyun itself or a defect is found. Not Ant Alipay (go-alipay) or
  demo API wiring.
---

# go-aliyun 库开发

事实以 [CLAUDE.md](../../../CLAUDE.md) 为单一事实源；通用规范见 [docs/GO_LIBS.md](../../../../docs/GO_LIBS.md)。

## Hard rules

- **Green 内容安全 only**；勿混用 go-alipay 或支付宝 OpenAPI。
- 依赖 go-httplib（+ go-logging 间接）；无 viper/env/Fatal/单例；AccessKey 禁入日志。
- 签名算法或 Green 路径/场景变更 = 破坏性 → CHANGELOG + major。
- 提醒人打 tag；不碰应用侧 go.mod。

## 流程

1. 读 [doc.go](../../../doc.go) + `go doc .`。
2. 实现 + 测试（httptest 覆盖 text/image 路径、Authorization、错误响应）。
3. 同步 doc.go / example_test.go / CHANGELOG.md。
4. `go build ./... && go test ./...`。
5. 提醒打 tag。

## Done checklist

- [ ] 未误写成支付宝或无关阿里产品 SDK
- [ ] httptest 覆盖 CheckText/CheckImage 与签名头
- [ ] CHANGELOG / example 已同步；已提醒打 tag