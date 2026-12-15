# 网关管理平台对接需求清单

**R4B 补充要求**　2026-12-15 起，[GW32 R4B](../../docs/gw32-r4b-poe-review.md) 须分开展示签名授权、运行能力、最近上行及双组件库存。供电来源未知。无运行报告时关闭设备操作。首次下发和凭据领取要求能力报告在 90 s 内有效。两组件固件均须显式匹配 R4B。

版本：1.2 · 日期：2026-11-19 · 统一标准：`GW32-E2E-1.1`

本文定义网关管理平台与 ESP32-S3、nRF54L15 贯通所需的业务、接口和验收要求，补充现有整个平台需求，不替换用户、项目、数据处理、客户投递、AI、部署和运维等既有功能。统一裁决见[端到端标准](../../docs/gateway-end-to-end-standard.md)；开发落点见[平台开发文档](gateway-platform-development.md)。

本版对应平台源码、机器 Schema/OpenAPI、配置界面，以及 ESP32-S3/nRF54L15 0.3.0 的贯通实现。下文“必须”继续表示产品与协议要求；源码实现、软件测试、部署和实板验收分别记录，不能相互代替。具体交付与验证边界见[三方实现记录](../../docs/gateway-alignment-implementation.md)。

本版落实[差距统一开发方案](../../docs/gateway-alignment-development-plan.md)及[Beacon 过滤规范](../../docs/beacon-filter-spec.md)，保留原 59 条 PLAT-GW 需求、11 项验收编号。新增过滤要求继续使用 BFLT 编号追溯。新增库存、能力、快照、签名时间及 Peripheral 接口已注册路由并纳入正式 Schema；数据库追加迁移 v5，不改历史迁移 v1～v4。部署方仍须导入真实签名清单并按板级验证结果授予能力，不能因升级程序自动开放全部功能。

## 1. 三端职责与协议边界

| 主体 | 必须承担的职责 |
| --- | --- |
| 管理平台 | 身份与权限、目标配置及修订、持久任务、原始数据接管、UUID 解析、规则授权及自动连接决策、组件固件制品与部署、网络本地/远程冲突裁决、证据与审计 |
| ESP32-S3 | 网络与本地网页入口、平台协议执行、nRF UART 适配、双射频采集去重、可靠存储与重传、配置试用回退、双组件升级编排、自身 BLE 功能 |
| nRF54L15 | 按配置扫描与过滤、原始观测上报、BLE Central/Peripheral 与广播、UART 执行/读回、通过 ESP UART 升级 |

平台到 ESP 使用[平台协议](gateway-protocol.md)；ESP 到 nRF 使用[UART 协议](gateway-uart-protocol.md)。平台不直接下发任意 UART 二进制，也不把 UART ACK 当作云端任务完成。两个协议保留各自版本，`GW32-E2E-1.1` 是跨端约束标识，不是替换线缆帧或 JSON `schemaVersion` 的新字段。

## 2. 身份、能力与兼容性

| 编号 | 需求 |
| --- | --- |
| PLAT-GW-001 | 网关身份由可信登记与凭据绑定 namespaceId/gatewayId；HTTP 身份、MQTT 身份及 topic 作用域必须一致，不能只相信消息正文自报身份。 |
| PLAT-GW-002 | 权限按操作者及实例/项目/组/网关范围检查；自动规则执行时再次检查规则所有者权限和网关授权，撤权后不得继续生成任务。 |
| PLAT-GW-003 | 设备能力以签名清单为平台授权上限，实际执行能力为清单、ESP 驱动、角色资源状态、nRF HELLO 的交集。一个目标的能力不得赋给另一目标。 |
| PLAT-GW-004 | 保留参考协议 1.0 与 GW32 控制扩展；GW32 原始采集消息使用 schemaVersion 1.1，任务、结果、状态等仍使用各自既有 1.0 信封。禁止全局替换版本字符串。 |
| PLAT-GW-005 | 配置键使用 `radios.nrf54` / `radios.esp32`；任务和 capture.radio 使用 `NRF54` / `ESP32`；缺省 radio 的既有兼容路径仍指向 NRF54。 |
| PLAT-GW-006 | 网关型号及硬件版本代表整机；组件标识区分 GATEWAY（ESP 主机）与 NRF54。不得用 ESP 版本证明 nRF 的源版本兼容性。 |

## 3. 上行采集、解析与确认

| 编号 | 需求 |
| --- | --- |
| PLAT-GW-007 | MQTT 与 HTTPS 提供相同的遥测、任务、结果、应用 ACK 和状态语义；ESP 两通道共用任务 journal 和持久队列。MQTT QoS 1、retain=false，PUBACK 不等于应用持久接管。 |
| PLAT-GW-008 | 原始事件完整保留 payloadBase64、稳定 eventId、时间质量和 capture；不得仅上报解析结果而丢失原始 BLE AD/GATT 值。 |
| PLAT-GW-009 | 单批最多 200 条、单条原始载荷不超过 64 KiB、批次原始总量不超过 256 KiB、HTTP JSON 不超过 1 MiB；内部 upload.batchMaxRecords 可到 1000，ESP 必须拆为合法批次。 |
| PLAT-GW-010 | 平台在原文、收据和处理任务同事务持久化后才返回 RAW_PERSISTED；ACK 匹配 namespaceId/gatewayId/batchId，逐项 ACCEPTED/DUPLICATE 才允许 ESP 回收。身份相同内容不同必须显式冲突，不能视为重复成功。 |
| PLAT-GW-011 | UART CUSTODY 只证明 ESP 可恢复接管；平台 RAW_PERSISTED 只证明平台原始数据接管；客户最终交付另有应用 ACK。三个边界不得混用。 |
| PLAT-GW-012 | 跨 nRF/ESP 观测去重由 ESP 执行，一对一配对且保留 nRF 为主记录，capture.observedBy 表示双路共同观察。平台按稳定事件身份处理重传，不用 MAC/UUID/载荷全局去掉后续周期广播。 |
| PLAT-GW-013 | ADV 和 SCAN_RSP 分别上报；跨射频相同报告合并与平台 500 ms ADV/SCAN_RSP 证据配对是两项独立处理，不得混为一个窗口。时钟不可信时保留数据但不得借此触发需要可信新鲜度的自动连接。 |
| PLAT-GW-014 | 解析服务 UUID 支持 16/32/128 位以及合法服务数据字段，规范为小写完整 128 位 UUID，同时保留来源宽度及证据。UUID 类型由 AD type 和载荷结构决定，不依赖字符串长度猜测广播字节布局。 |
| PLAT-GW-015 | 保留现有解析、隔离、原文重解析、字段映射、HTTP/MQTT 客户投递和背压行为；不因新增网关对接标准变更既有客户数据功能。 |

## 4. 任务、配置与状态

| 编号 | 需求 |
| --- | --- |
| PLAT-GW-016 | 管理端以 Idempotency-Key 创建任务，平台生成 taskId/requestDigest；同一键重试保持原请求与摘要。任务已受理、已发送、已执行、已验证必须分别展示。 |
| PLAT-GW-017 | 每网关当前只放行一个在途业务任务；UNKNOWN 持续占用且允许诊断对账，不以超时自动确认失败并重做可能已发生的 GATT 写入、重启或升级。 |
| PLAT-GW-018 | 只取消尚未投递任务；当前无下发 CANCEL 协议。任务到期停止尚未执行的后续动作，但不撤销已发生的物理副作用。 |
| PLAT-GW-019 | 结果 resultId/resultSequence 稳定，重投不得重新执行；结果在平台事务提交后返回 RESULT_PERSISTED，逐项 ACCEPTED/DUPLICATE 才完成 ESP 结果出队。 |
| PLAT-GW-020 | 配置更新使用 ETag/If-Match、expectedReportedRevision、Idempotency-Key；desiredRevision 由平台分配，reportedRevision 只依据合法执行证据前进且不得回退。 |
| PLAT-GW-021 | 一次扩展配置只修改 network、一个 radios 目标、或既有配置之一；一个 radio 只修改扫描组或广播组。ESP 合并该组持久快照后校验和执行，数组/字节段整体替换。 |
| PLAT-GW-022 | 配置查询中的 desired/reported 是最近配置补丁；平台汇总视图的 complete=false、valueSemantics=ACKNOWLEDGED_PATCH_NOT_RUNTIME_READBACK 明确表示不完整且不是运行读回，不得用它覆盖 ESP 完整持久目标；成功结果 details.configuration 回显原请求，details.effective 可独立报告量化及实际状态。 |
| PLAT-GW-023 | 只有设备结果通过内容与证据校验且为 SUCCEEDED/VERIFIED，才可显示任务成功。HTTP 2xx、MQTT PUBACK、UART 命令响应或 revision 分配都不能单独证明成功。 |
| PLAT-GW-024 | 诊断与状态保留网络、BLE、存储、固件版本、队列、丢弃和回退信息；目标配置与实际运行状态分别表达，敏感凭据不得出现在普通状态、审计和诊断包。 |

## 5. 扫描、过滤与对外广播

| 编号 | 需求 |
| --- | --- |
| PLAT-GW-025 | nRF 和 ESP 都保留独立扫描配置 enabled/active/intervalMs/windowMs；10–10240 ms 且 window≤interval。平台使用毫秒整数，UART 使用 0.625 ms tick；实际量化值通过有效状态体现。 |
| PLAT-GW-026 | 基础过滤 minRssi 范围 -127–20 dBm；扩展对象允许 null 清除阈值，旧顶层 filters 保持旧约束。UUID/厂商列表每项上限 128，空数组表示清除。UART -128 哨兵只用于适配层，不作为新的平台 RSSI 值。 |
| PLAT-GW-027 | 基础过滤中不同类别 AND、同一列表 OR；Beacon 规则最多 8 条，按顺序首个命中生效。存在 ALLOW 规则且全未命中则拒绝，仅 DENY 或空规则则默认放行。ADV/SCAN_RSP 各自过滤。 |
| PLAT-GW-028 | Beacon 规则采用 action/reportKinds/adType/offset/valueBase64/maskBase64；匹配字节 1–24、掩码等长且非全零，offset+长度≤254。Schema 能表达 EXT 规则不代表已验证目标扩展扫描能力。 |
| PLAT-GW-029 | 平台可分别开启、关闭两路广播，定义广播模式、内容和频次，使用具有 revision 的 CONFIGURE；启停保留其他参数，更新内容不清除扫描规则。 |
| PLAT-GW-030 | 广播 mode 为 NONCONNECTABLE、SCANNABLE_NONCONNECTABLE、CONNECTABLE_SCANNABLE；间隔 100–10240 ms。可连接广播同时要求目标 BLE_ADV 与 BLE_PERIPHERAL，nRF 还检查 HELLO 能力位。 |
| PLAT-GW-031 | Beacon 与自定义广播均以 advDataBase64/scanResponseBase64 表达完整原始 AD，每段解码 0–31 字节；NONCONNECTABLE 的扫描响应必须为空。平台可提供内容生成界面，但不得自动注入改变已提交的 AD 字节。 |
| PLAT-GW-032 | 广播查询区分已保存配置与真实启停状态；BLE 诊断须能沿 ESP 读取 nRF GET_ADV_CONFIG/GET_ADV_STATUS。nRF 重启默认关闭，由 ESP 恢复已提交目标；同启动周期 UART 重握手不丢目标。 |

### 5.1 Beacon V2 的统一需求映射

本节补充 PLAT-GW-025～032 和 PLAT-GW-AT-04/05；精确字段、BFLT 要求和共同测试向量以 [Beacon 过滤规范](../../docs/beacon-filter-spec.md)为唯一依据。`beaconFilterV2` 已纳入 Schema、平台校验与字节编译、配置界面、ESP 编码器和两路匹配器；只有目标设备具备对应能力才允许下发，旧固件不自动获得 V2 支持。

| 主题 | 必须一致的规则 |
| --- | --- |
| 名称、UUID、信号强度、Major/Minor | `fieldMask` 的 bit0～5 依次选择 NAME、IBEACON_UUID、RSSI、MAJOR、MINOR、SERVICE_UUID；选择位和实际谓词字段一一对应。iBeacon UUID 与 GATT 服务 UUID 分开，不能互相代替。 |
| 内容掩码 | 名称与 UUID 按等长字节掩码比较；Major/Minor 解析 iBeacon 大端 u16 后比较 `(actual & mask)==(value & mask)`。启用字段的掩码不得全零，同一规则内所有已选条件 AND。 |
| RSSI | 支持字段选择掩码及 RANGE/BITS 两种显式模式。RANGE 两端均必填，采用有符号 dBm 闭区间；BITS 对合法有符号 RSSI 的 8 位补码执行掩码比较。BITS 不能描述成“信号强于某值”，未知 RSSI 不得当有效样本。 |
| 名称语义 | 1～29 个原始字节；EXACT/PREFIX 与 COMPLETE/SHORTENED/ANY 显式选择。按字节比较，不自动大小写折叠、Unicode 归一化或正则匹配；显示文本由界面转换为 UTF-8，协议以 Base64 字节为准。 |
| 规则与解析 | 最多 8 条有序规则，首条命中决定 ALLOW/DENY；存在 ALLOW 而无命中则拒绝，否则按既有默认动作。iBeacon UUID/Major/Minor 必须取自同一完整 25 字节 Manufacturer AD 值，固定前缀 `4C 00 02 15`，不能拼取不同 AD 字段。 |
| 单报告与关联报告 | REPORT 保留单报告判断；ADV_SCAN_RSP_PAIR 仅用于 legacy 主动扫描，reportKinds 只能 LEGACY_ADV，窗口固定 500 ms。同 radio/boot/revision/真实地址类型及地址下只能有一个可配前序 ADV；歧义、超时、满缓存或缺少 SCAN_RSP 均拒绝并计数，不能在仅 DENY 规则时借缺失数据绕过。RSSI 使用 ADV 值。 |
| 旧版兼容与切换 | 既有 `beaconRules` 六字段与单 AD 规则语义保留。切到 V2 时同一 CONFIGURE 原子提交 `beaconRules:[]` 与 V2 对象；反向提交 `beaconFilterV2:null` 与旧列表。合并目标不得同时激活两套规则，禁止静默降级或拆成两次任务形成过滤空窗。 |
| 基础过滤及两 radio | 基础 filters 继续先执行，与 V2 条件取交集；PAIR 按规范的关联上下文评估。两 radio 独立配置，同一采集任务需要等价目标时分别下发，不复制覆盖。 |
| 能力、容量与版本 | 分别使用 NRF54_BLE_FILTER_V2 / ESP32_BLE_FILTER_V2，并检查签名授权、实际实现与板级验证交集；nRF 目标还须 HELLO bit13。保留现有帧/消息版本。校验 JSON 后必须计算规范二进制编码大小，完整 profile 体≤3070 字节；超限整项拒绝，不截断规则或掩码。 |

平台界面提供选择字段、有效掩码、RSSI 模式、REPORT/PAIR 模式、完整编码长度和离线 AD 样本预览；合并后的基础 filters 与 V2 同时生效，能力不足时不可下发。预览只检查提交样本，不宣称已在现场扫描命中。PLAT-GW-AT-04 增补名称前缀/精确、两种 UUID、大小端、掩码边界、RSSI 负数、同规则 AND、仅 DENY 缺失报告防绕过、原子切换与超长拒绝，具体期望值复用 BFLT 向量，不能各端重新解释。

## 6. GATT 与自动连接

| 编号 | 需求 |
| --- | --- |
| PLAT-GW-033 | 保留 GATT_CONNECT/DISCONNECT/READ/WRITE/SUBSCRIBE/UNSUBSCRIBE；按 radio、地址类型、规范 UUID、connectionRef、超时及能力校验。报告实际安全级别、MTU、服务发现及订阅 CCC 证据。 |
| PLAT-GW-034 | 自动连接由服务器解析原始 AD 并按显式授权规则生成 NRF54 的 GATT_CONNECT；不能让 ESP/nRF 自建未授权自动连接策略，也不能把 ESP32 单独观测当成 nRF 已见的可连接证据。 |
| PLAT-GW-035 | 自动连接前验证稳定对端登记、规则启用及 revision、范围权限、广播新鲜度/RSSI、可连接标志、所需 UUID 与目标能力；对端跨网关独占，限速及冷却保持既有规则。 |
| PLAT-GW-036 | autoTrigger 由服务器生成并关联 advEventId、规则 revision、规范 UUID 和来源；ESP 校验本地证据，nRF 执行连接及服务发现。服务不存在不能报业务连接成功。 |
| PLAT-GW-037 | connectionRef 绑定 radio、控制器 boot ID 和连接 ID，不能只用易复用的控制器 handle；断链事件建立墓碑，迟到成功结果不得复活已断连接。 |
| PLAT-GW-038 | nRF Peripheral 可连接广播、服务发现、订阅及写入路径继续保留；Peripheral 收件 0x22 进入 ESP 本地持久 inbox，与云端 Central GATT 值上报区分。手机 ATT 成功不代表平台业务已执行。 |
| PLAT-GW-039 | UNENCRYPTED/BONDED_ENCRYPTED 等安全要求不得在执行时静默降级；ESP 已实现原生 Peripheral、可连接广播及预置 bond 的加密连接路径，但仍按实际能力、已验证角色组合及真实链路安全证据放行。自动连接继续由平台面向 NRF54 决策，不把该支持集差异改成 ESP 自主自动连接。 |

## 7. 本地 Wi-Fi 配网与平台远程配置

| 编号 | 需求 |
| --- | --- |
| PLAT-GW-040 | 保留手机/笔记本连接 ESP SoftAP 的本地网页配网，支持 Wi-Fi STA、Ethernet、DHCP/静态 IPv4 和主备顺序。平台远程配置复用同一候选试用/回退语义；现场入口无需伪造云端任务。 |
| PLAT-GW-041 | 普通 network 配置只携带 credentialRef；远程密码经独立受权接口安装，设备加密存储成功才回 INSTALLED。未安装或 SSID/security 不匹配的凭据不得用于远程网络切换。 |
| PLAT-GW-042 | networkGeneration/localRevision 为规范十进制 uint64 字符串；平台配置 revision 为 JSON 安全整数。必须分别管理，不能以本地成功推进平台 desiredRevision。 |
| PLAT-GW-043 | 设备上报保存目标、实际网络、activeInterface、localOverride、verificationState、lastKnownPlatformRevision。LOCAL_ONLY 与 PLATFORM_CONNECTED/PLATFORM_SYNCED 不等价；同一 generation 下实际故障切换可变，不得改写保存目标。 |
| PLAT-GW-044 | 远程切换逐个验证变更接口及候选首选路由，应用连接绑定候选接口，并获得先持久后确认的网络试用结果；失败/到期/提交前重启回退。仅获得 IP 或连通公网不等于平台可达。 |
| PLAT-GW-045 | 本地修改与远程目标冲突使用 ADOPT_LOCAL/APPLY_PLATFORM、If-Match、expectedNetworkGeneration、snapshotId 及服务器生成 resolutionToken 裁决；不得用旧页面或手工 token 覆盖本地状态。 |
| PLAT-GW-046 | 清除 localOverride 必须引用已成功的配置任务和新世代，ESP 先取得匹配成功结果应用 ACK，再清除覆盖。已发送或 UNKNOWN 任务不得通过 cancelQueued 释放所有权。 |
| PLAT-GW-047 | 本地入口要求物理配网窗口和本地认证，密码不进入普通任务、审计和诊断。平台远程秘密当前为服务器可信解密再加密存储的模式，不能宣称设备独占端到端密封。 |

## 8. 双组件 OTA 与本地 ESP OTA

| 编号 | 需求 |
| --- | --- |
| PLAT-GW-048 | 平台 FIRMWARE_UPGRADE 保留 component=GATEWAY/NRF54，省略时兼容 GATEWAY。GATEWAY 为 ESP 自身 OTA，NRF54 由 ESP 下载验证后经 UART 升级。两组件版本及升级证据分别记录。 |
| PLAT-GW-049 | 固件制品使用签名 manifest 原始 UTF-8、签名、公钥标识、imageFormat、精确大小、SHA-256、型号/硬件/源版本兼容信息；验签不得先解析重排再序列化替代签名原文。 |
| PLAT-GW-050 | 远程制品下载绑定所属网关、在途未过期任务及制品；有效期和授权必须覆盖下载、擦写和提交窗口。本地上传使用本地授权和单调期限，不要求云端任务；签名不替代任一入口的执行授权。 |
| PLAT-GW-051 | NRF54 要求 FIRMWARE_UPGRADE、NRF54_UART_DFU_1 与 UART DFU 能力；镜像为 MCUBOOT_SIGNED_BIN，不能把裸 bin/merged.hex 作为同类制品。成功须含组件、新版本、新 nrfBootId、bootConfirmed=true 和匹配摘要。 |
| PLAT-GW-052 | GATEWAY 新固件完成自检和启动确认后才成功；保留 ESP 90 s 与 nRF 120 s 各自试运行约束，失败回滚并可对账。nRF 启动变化须按持久阶段区分下载中断与 READY 后试启动，不能一律判回滚；重新传输须有效授权并从 0 BEGIN，不强制同任务自动重传。下载完成、串口写入完成、设置启动分区均不等于升级成功。 |
| PLAT-GW-053 | ESP 本地网页 OTA 与远程 OTA 使用相同签名包、大小/摘要/型号/版本校验与全局升级互斥；本地入口由物理窗口及本地会话授权，以 LOCAL/uploadId 记录，不能编造 taskId/requestDigest/远程结果。 |
| PLAT-GW-054 | 本地 OTA 可离线完成，试启动和恢复不以互联网或可信 UTC 为必要条件，联网后报告真实当前状态；必须保持启动确认、回滚和断电恢复要求。升级窗口与会话关闭后停止尚未提交的操作，提交结果不明时保留证据及互斥进行对账。 |
| PLAT-GW-055 | nRF 源版本兼容约束必须来自独立可信组件库存：挑战及世代匹配、CONFIRMED_ARTIFACT、签名制品与实际镜像一致、bootConfirmed=true，且证据不超过 60 s 并匹配当前 nrfBootId。证据缺失/过期/启动变化时，对非空 fromFirmwareVersions 返回 FIRMWARE_COMPONENT_VERSION_UNKNOWN；不得用 ESP firmwareVersion、VERSION_ONLY 或制品查询结果代替。 |
| PLAT-GW-056 | 自动连接新鲜度、远程任务有效期、TLS 和远程升级授权依赖可信 UTC；时间来源的可认证性、误差与启动后可信门槛必须完成验证，不能把制造指定 SNTP 服务器等同密码学认证。本地离线 OTA 使用本地授权和单调期限，不因此增加 UTC 前提。 |
| PLAT-GW-057 | nRF 升级失败或试运行未确认时保留通过板级复位恢复的要求；只有软件 DFU 命令、等待和重新 HELLO 不等于硬件复位恢复已完成。 |
| PLAT-GW-058 | Peripheral 业务透传使用独立 Security2 客户端身份、route 授权、PG 分片与业务身份，平台通过正式 PeripheralEventBatch/PeripheralEventAck 合同接收，持久后返回 PERIPHERAL_PERSISTED。下行 PERIPHERAL_NOTIFY 必须取得同会话、同 businessId 的手机 APPLIED 才可成功；STORED、ATT 或 Notify 发送成功不等于业务完成。PERIPHERAL_DISCONNECT 必须取得真实断链证据，不借用 Central GATT 字段。 |
| PLAT-GW-059 | ESP 保存各组完整目标并在重启后恢复；独立完整快照接口提供六组配置、来源、摘要、世代及不可变历史。下载仅保存恢复候选，不自动覆盖设备。显式 CONFIGURE/sourceSnapshotId 必须引用本网关完整历史快照，以新 revision 一次恢复一个完整组，并保留任务所有权及本地网络覆盖裁决；complete=false、缺组或存在阻塞状态均不可作为全量恢复依据。 |

## 9. 验收清单

下列用例是贯通验收门槛；代码单元测试、主机模拟器或文档检查通过均不替代实板用例。

| 用例 | 覆盖范围 | 通过条件 |
| --- | --- | --- |
| PLAT-GW-AT-01 | 身份、能力、两种传输 | 错身份/错 topic 拒绝；HTTP/MQTT 产生相同事件与任务语义；未实现能力不虚报。 |
| PLAT-GW-AT-02 | 上行与应用 ACK | CUSTODY、RAW_PERSISTED、客户 ACK 分别故障注入；断电、丢 ACK 后稳定身份重传，只有正确逐项 ACK 触发回收。 |
| PLAT-GW-AT-03 | 双路扫描去重 | 同一报告一对一合并、nRF 主记录、observedBy 正确；周期广播不被无限去掉；不可映射时间不强合并。 |
| PLAT-GW-AT-04 | 过滤和 UUID | RSSI null/空数组/首条规则/16、32、128 位 UUID 边界一致；ADV 与 SCAN_RSP 不混作同一原始报告。 |
| PLAT-GW-AT-05 | 广播 | 两目标独立启停、Beacon/自定义内容、间隔量化与读回；不支持角色显式拒绝；重握手、重启、更新失败回退后目标可解释。 |
| PLAT-GW-AT-06 | 任务与修订 | 重复请求、重投任务、迟到 ACK、摘要冲突、过期、UNKNOWN 不造成重复副作用或 reportedRevision 回退。 |
| PLAT-GW-AT-07 | 自动连接与 GATT | 授权规则触发、撤权及时阻止、UUID 服务发现、不新鲜证据拒绝、跨网关独占、模糊写入 UNKNOWN、迟到结果不复活断链。 |
| PLAT-GW-AT-08 | 本地与远程配网 | 手机/笔记本完成本地设置；每候选接口应用探测失败回退；本地覆盖裁决及并发旧 ETag 不覆盖新配置；密码无明文泄漏。 |
| PLAT-GW-AT-09 | 平台双组件升级 | 两组件签名/摘要/版本独立，下载权限及过期有效，擦写和重启断电可恢复，真实试运行和确认后才能成功。 |
| PLAT-GW-AT-10 | 本地 ESP OTA | 同包本地/远程一致，离线本地升级不制造远程任务，窗口关闭/慢上传/提交状态不明行为受控，回滚可验证。 |
| PLAT-GW-AT-11 | 长时间运行 | 满盘背压、断网缓存、Wi-Fi/BLE 共存、多连接/广播调度和恢复均有真实计数及容量边界，不静默丢未确认数据。 |

## 10. 实现状态与验收边界

| 项目 | 本版实现 | 部署与验收要求 |
| --- | --- | --- |
| ESP MQTT 通道 / C02 | HTTPS/MQTT 共用任务与持久队列，使用相同应用 ACK；候选网络试用仍绑定受测接口执行 HTTPS 探测 | 验证 TLS、重连、丢 ACK、通道切换和实网背压，PUBACK 不触发业务回收。 |
| 广播状态 / C03 | 配置完整读回并核对实际广播状态；PAUSED 需要真实 Peripheral 连接证据 | 实测启停、角色切换、故障回滚和两 radio 的实际状态。 |
| nRF 复位 / C04 | 持久恢复意图、有限重握手及最多一次板级复位路径已实现；硬件复位默认关闭 | 仅在确认板级接线、有效电平和时序后启用；保留失联及回滚实板验证。 |
| Peripheral 业务 / C05 | 独立身份与 route 授权、持久业务收件、HTTP/MQTT 上行、关联 NOTIFY/DISCONNECT 和 APPLIED 证据 | 登记客户端及制造凭据；通用业务传输不替代业务系统自己的处理器或客户交付 ACK。 |
| 独立组件库存 / C06 | 挑战、CAS 世代及真实运行证据分级；只读 component-artifact 查询关联已导入的签名制品 | 未导入的离线本地 OTA 镜像保持 VERSION_ONLY；查询本身不能证明设备运行该镜像。 |
| 能力与 ESP BLE / C07 | 制造清单验签、身份绑定及运行能力交集；原生 Peripheral 和预置 bond 路径已实现 | 签名 capabilities 是上限；availableCapabilities 体现当前交集。无当前 nRF 身份时 nrfBootId=null，不能沿用旧 boot 证据。 |
| 完整恢复快照 / C08 | 六组完整性校验、稳定摘要/世代、不可变历史与 sourceSnapshotId 受控单组恢复 | 原最近补丁视图仍 complete=false。缺基线、UNKNOWN、在途配置或 localOverride 必须阻止自动恢复。 |
| 可信 UTC / C09 | nonce/boot 绑定的 Ed25519 时间包、设备误差区间及单调任务预算 | 配置独立时间密钥并核实服务端时间源；未建立可信锚时不开放依赖 UTC 的远程动作，本地离线 OTA 不受此限制。 |
| nRF 传输中重启 / C11 | 按 journal 区分传输中断、FINISH 不确定状态和试启动，核验实际镜像后确认 | 断电实测；重新传输仍须有效授权并从 0 BEGIN，不强制同任务自动重传。 |
| Beacon V2 / C12 | 正式 Schema、平台编译/容量校验、字段掩码界面、离线预览及两 radio 实现 | 按目标能力放行并完成 BFLT 实板向量，不能因软件测试通过而开启未经验证的角色组合。 |

新增能力包括 `NRF54_BLE_FILTER_V2`、`ESP32_BLE_FILTER_V2`、`PERIPHERAL_BRIDGE_1`、`PERIPHERAL_NOTIFY`、`PERIPHERAL_DISCONNECT`、`COMPONENT_INVENTORY_1`、`CONFIG_SNAPSHOT_1`、`SIGNED_TIME_1`；既有能力继续保留。R4B 在首次报告前视为无可用能力。平台在已有运行报告时依据 availableCapabilities 放行，签名清单仍为授权上限。旧设备继续使用既有合同，不通过猜测能力启用新端点。

平台 Go 测试、前端类型检查/构建和输入测试已执行；ESP/nRF 主机测试及目标构建的具体范围见[三方实现记录](../../docs/gateway-alignment-implementation.md)与各固件验证文件。AT-01～11 仍须记录固定硬件、固件、平台版本和故障注入证据，不能以接口已实现代替联合实板验收。
