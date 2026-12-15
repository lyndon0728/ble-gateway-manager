# 网关文档索引与维护约定

2026-12-15 更新。使用 R4B 首板时先查阅 [PoE 与 AT2401C 审查及对接记录](gw32-r4b-poe-review.md)和 [12 项人工补充用例](manual-tests/r4b-poe.md)。

## 阅读顺序

| 顺序 | 文档 | 用途 |
| --- | --- | --- |
| 0 | **[三方贯通统一标准 GW32-E2E-1.1](gateway-end-to-end-standard.md)** | nRF、ESP、平台唯一职责/映射口径，C01～C12冲突与开发决策 |
| 实施方案 | [差距统一开发方案](gateway-alignment-development-plan.md) | 各差距的接口、状态、持久化、实施责任及关闭门槛 |
| Beacon专题 | [组合掩码过滤规范 BFLT-2.0](beacon-filter-spec.md) | 名称、UUID、RSSI、Major/Minor，18条专项需求、16项共同验收；0.3.0共享引擎及平台编辑/预览已实现 |
| 1 | [系统需求与验收清单](gateway-requirements.md) | 理解服务器、ESP和nRF职责及整机范围 |
| nRF | [nRF54L15需求](nrf54l15-requirements.md) / [开发文档](nrf54l15-development.md) | 既有系统需求映射、UART/BLE/广播/Peripheral/DFU 实现与贯通边界 |
| 2 | [ESP32-S3详细需求](esp32s3-requirements.md) | 182条需求和50个专项验收场景 |
| 3 | [ESP32-S3开发指南](esp32s3-development.md) | 工程结构、模块接口、调度/状态机、双OTA和实施步骤 |
| 平台 | [平台贯通需求](../server/docs/gateway-platform-requirements.md) / [开发文档](../server/docs/gateway-platform-development.md) | 59条三方集成需求、11项贯通验收；保留平台其他功能 |
| 配网专题 | [本地网页与平台远程网络配置](esp32s3-network-provisioning.md) | SoftAP、手机/笔记本、密码部署、在线/离线保存和版本对账 |
| OTA专题 | [ESP本地与远程OTA](esp32s3-ota.md) | 签名制品、授权、候选槽、启动确认与恢复 |
| 4 | [ESP持久化与恢复设计](esp32s3-persistence.md) | 对象、提交、接管、重放、GC与掉电恢复 |
| 5 | [ESP验证计划](esp32s3-validation-plan.md) | 测试步骤、故障注入、证据、覆盖和阶段门槛 |
| 人工测试交接 | **[人工执行总册](gateway-manual-test-plan.md)** / [记录模板](manual-tests/record-template.md) | 上板准备、无线/Beacon、网络/OTA、平台贯通及95项原验收追溯；全部人工结果待填写，C05手机蓝牙业务范围待确认 |
| 6 | [系统对接指南](gateway-integration.md) | 两层协议的端到端时序 |
| 接口依据 | [UART协议](../server/docs/gateway-uart-protocol.md) / [服务器协议](../server/docs/gateway-protocol.md) | 二进制字段和云端消息的权威定义 |
| 现有实现 | [nRF工程](../firmware/nrf54l15/README.md) / [ESP工程](../firmware/esp32s3/README.md) / [服务器联调](../server/docs/protocol-v11-integration.md) | 实际源码、工具、模拟器及其验证边界 |

## 后续文档格式

按用户要求，**后续新增和更新的项目需求、开发设计、接口说明、测试计划/记录、发布说明和决策记录均使用Markdown（`.md`）作为维护源文件**。使用UTF-8、仓库约定的LF换行，文件名稳定，中文正文配合准确的字段/API名称。

图表优先使用Markdown表格、Mermaid或附带明确说明的图片。机器可执行的Schema、构建配置、分区表、源码、测试数据和原始仪器证据保持其必要原生格式，由Markdown解释和引用。既有历史文件保留，本规则不自动触发历史格式转换或删除。

## 内容与变更规则

1. 每份文档写明日期、版本、依据与状态：设计、已实现、已测试分别描述。
2. 保持已有系统需求及 `ACC-*`、`ESP-*`/`ESP-AT-*` 编号；nRF专项映射原系统编号，平台专项使用其独立编号。已有编号不重复分配或因排序改变。
3. 开发函数名/目录若尚不存在，标注“计划接口/计划目录”；构建命令给出前提，不能把未执行命令写为成功记录。
4. 外部协议变化须同步两层协议、Schema和实现，再更新需求、设计与验证映射；内部状态不得直接变成新线上字段。
5. 用相对路径连接仓库内资料；使用官方来源链接核对外部API，并记录SDK版本。不要只引用本机绝对路径作为可交付依据。
6. 记录实际测试命令、提交号、SDK/板版本、输入、预期、实际、证据和限制。主机替身通过不等于目标编译、射频或整机OTA通过。
7. 检查相对链接、代码块、编号唯一性、需求与用例覆盖以及`git diff --check`；不要伪造测试日期或通过状态。
8. 源码未实现、接口未冻结、硬件未连接等情况明确标记；公开文档和示例不包含token、密码或私钥。

## Markdown记录模板

以下模板仅用于之后实际发生的设计决策或测试，不是已经执行的记录。

```markdown
# 记录标题

| 项目 | 内容 |
| --- | --- |
| 日期 / 文档版本 | 实际日期 / 版本 |
| 关联需求 / 用例 | ESP-... / ESP-AT-... |
| 源码提交 / SDK / 板版本 | 实际标识；未知写未确认 |
| 状态 | 设计 / 未执行 / 通过 / 失败 / 阻塞 |

## 输入与前置条件

记录配置、设备、数据及授权范围。

## 方案或执行步骤

列出决定或实际执行内容。

## 结果与证据

分别写预期、实际及仓库相对证据链接；未执行不得填写通过。

## 限制与后续动作

说明未解决项、责任模块及影响。
```

- [三方协议对齐实现与交付记录（ESP/nRF 0.3.0）](gateway-alignment-implementation.md)：源码矩阵、制造信任材料、平台迁移及验证边界。
