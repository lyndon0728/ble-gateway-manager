# GW32 R4B PoE 网关代码审查与平台对接

2026-12-15　适用工程首板 `GW32_R4B_88272871_TENT_R3`，项目 `SWGW02 20261113 / ESP32S3AT / PCB1_5`。本次从 `2d7cc48` 审查，ESP32-S3 更新为 0.3.1，nRF54L15 沿用 0.3.0。旧版通用配置仍保留。制造、接线与测试人员应先核实手中板号。

## 一、审查结论

| 优先级 | 发现及影响 | 本次处理与复查入口 |
| --- | --- | --- |
| P0 | 通用构建默认关闭以太网、禁用配网键。直接烧到 R4B 可能没有首次配网入口 | 增加[独立配置](../firmware/esp32s3/sdkconfig.gw32-r4b-poe)和[引脚编译检查](../firmware/esp32s3/main/gw_board_config.h)。[启动代码](../firmware/esp32s3/main/app_main.c)先检查制造身份、控制器和 SW1，再允许试运行确认 |
| P0 | CH390H 中断服务缺失会影响收包。安装失败或保存的网络启动失败可能阻断现场恢复 | [驱动](../firmware/esp32s3/components/gw_core/gw_network.c)补齐 ISR 服务、初始化清理和失去 IP 处理。[网络状态机](../firmware/esp32s3/components/gw_core/gw_core.c)保留已提交配置，区分控制器缺失、链路未接与配置回放错误 |
| P0 | 型号相同的旧板固件可能被选给新板。升级任务若省略组件会默认升级 ESP | [平台](../server/internal/platform/artifacts.go)、[设备](../firmware/esp32s3/components/gw_actions/gw_ota.c)与[升级表单](../frontend/src/pages/TaskPages.vue)核对目标组件、型号、硬件清单。库存确认使用相同的板型约束 |
| P1 | 签名授权上限可能高于当前驱动、射频与 nRF HELLO 能力。排队后能力还可能撤回 | [设备报告](../firmware/esp32s3/components/gw_cloud/gw_sync.c)要求 CH390 接口已创建。[平台控制](../server/internal/platform/control.go)在首次投递前重查，自动连接与 Wi-Fi 凭据也按运行能力放行 |
| P1 | 本地改网后，平台可能沿用旧路由做试用验收，或因缺少另一块网卡而拒绝单接口配置 | [网络任务](../server/internal/platform/network_provisioning.go)以设备本地目标为基线，冻结省略的顺序，按实际首选接口和发生变化的接口验证。ESP 构造配置候选时读取最新网络目标，Beacon V2 整体替换以清除旧 PAIR 参数 |
| P1 | 旧资料的复位针号不适用于 R4B。管理界面也容易将当前走以太网误读为 PoE 供电 | 按本版网表修订 UART 接线。在[网关概况](../frontend/src/features/gateway/GatewayHardware.vue)分别显示型号、网络能力、最近上行和组件证据，供电来源保持未知 |

## 二、核对依据与引脚

使用交付包内 `06_Review/Schematic.enet`、`06_Review/pin_crosscheck.csv`、`04_Checks/GW32_R4_Assembly139_Classifications.csv` 和 `04_Checks/夹具与USB供电验证.md`。引脚交叉核对表 SHA-256 为 `525406f6f734cae99566b5a5e47e5a6c14ce9ba9e2f0fed0d7284c3c180101e6`。硬件文件由硬件项目保管。下面的数字区分封装焊盘与 GPIO 编号。

| 功能 | MCU 焊盘和信号 | 电路另一侧 | 软件行为 |
| --- | --- | --- | --- |
| 以太网 CS、MOSI | U1-18 GPIO10、U1-19 GPIO11 | R58 → U4-17、R48 → U4-19 | CH390H，SPI2，模式 0，20 MHz 起测 |
| 以太网 SCLK、MISO | U1-20 GPIO12、U1-21 GPIO13 | R61 → U4-18、R57 ← U4-20 | 与 CS 同一 SPI 总线 |
| 网口中断、复位 | U1-22 GPIO14、U1-4 GPIO4 | U4-24 INT、R59 → U4-27 RESET_N | 由网口驱动管理，独立于 nRF 复位 |
| 配网键 | U1-23 GPIO21 | R12 上拉，SW1-2 按下为低 | 确认 SW1 已手工装配。稳定释放 100 ms 后按住 3 s，申请一次 600 s 授权窗口，持续按住不续期 |
| UART TX、RX | U1-10 GPIO17、U1-11 GPIO18 | R18 → U9-6 P1.05、R32 ← U9-5 P1.04 | UART1 ↔ UARTE20，3.3 V，1,000,000 baud，8N1 |
| UART RTS、CTS | U1-8 GPIO15、U1-9 GPIO16 | R33 → U9-8 P1.07、R37 ← U9-7 P1.06 | 双向硬件流控，低电平允许发送 |
| nRF 恢复 | U1-12 GPIO8 | U21 74LVC1G07 引脚 2 → 4，经 R9 至 U9-30 和 H2-5 | 默认输入释放。H2-4 为 SWDIO。实测前禁用软件强制复位 |
| AT2401C TXEN、RXEN | U9-37 P1.09、U9-38 P1.10 | R41 → U100-5、R40 → U100-6，R43/R42 下拉 | 高有效，MPSL 管理，ESP 和平台不直接切换射频引脚 |

U1 为 ESP32-S3-WROOM-1-N8R8，U9 为 nRF54L15-QFAA-R。GPIO5/6/7 分别为 SYS、NET、BLE 指示信号，未定义新的灯效或供电遥测。USB1 仅供电，ESP USB 数据在 H3-3/4。烧录工位遵循随板工艺，H2 统一供两颗芯片，H3-1 悬空，PoE、USB1 和夹具电源互锁。

[nRF 板定义](../firmware/nrf54l15/boards/gw32/gw32_nrf54l15/gw32_nrf54l15_nrf54l15_cpuapp.dts)的 UART、FEM 对应关系可沿用。冻结 NCS v3.2.1 的 `generic-fem-two-ctrl-pins`，见 [Nordic 两控制脚 FEM 说明](https://nrfconnectdocs.nordicsemi.com/ncs/latest/nrf/app_dev/device_guides/fem/fem_simple_gpio.html)。X1 为 32 MHz 外部负载方案，C54/C55 各 12 pF。X2 虽已装配，当前仍使用校准 LFRC。HFXO 2000 µs、前端收发建立时间各 10 µs、增益 22/14 dB 是现有工程参数，须由实测复核。默认 `CONFIG_GW_RADIO_VERIFIED=n`，仅接线一致不能开放射频。

## 三、制造、发布与回退

1. 以 `model=GW32I33V2`、`hardwareVersion=R4B` 作为本次清单及平台识别约定，大小写精确匹配。ESP 制造存储使用既有键 `model` 和 `hardware`，值依次为 `GW32I33V2`、`R4B`，不要把清单字段名 `hardwareVersion` 写作 NVS 键。`88272871` 和 `TENT R3` 留作批次追溯。写入前由制造方核对标签、签名清单、设备身份和平台记录。旧设备不自动改名，身份不匹配时停止启动，保留原存储。
2. 先在隔离环境更新平台后端与随附网页。沿用现有 API、数据库结构和 UART 帧版本，不新增 PoE 电源控制命令。用独立目录按 [ESP 构建说明](../firmware/esp32s3/README.md)选择 `-R4BPoe`，检查生成的 sdkconfig，防止复用通用或自动开窗配置。
3. 按既有制造流程提供加密存储、签名能力、独立配网凭据与时间信任材料。出厂镜像凭证和升级签名清单的 `compatibleModels` 必须包含 `GW32I33V2`，`hardwareVersions` 必须明确包含 `R4B`。ESP 打包时指定 `--model GW32I33V2 --hardware R4B`。签名前将编译配置、组件、版本和实际二进制摘要一起复核，签名清单本身不能证明引脚编译正确。
4. 按 `GATEWAY` 与 `NRF54` 分开试点。ESP 支持本地网页和平台任务，nRF 使用平台 → ESP → UART DFU。核对升级前后组件库存和确认事件。保留可恢复的同板型已确认镜像。试运行若控制器缺失、SW1 初始化失败或保存配置回放失败，停止确认并请求回滚。确认镜像如有网络故障，优先使用仍可工作的 SW1 恢复，保留配置和故障证据。

## 四、两段协议与平台判定

- [板内 UART](../server/docs/gateway-uart-protocol.md)继续使用 HELLO 协商。nRF 负责掩码扫描过滤、广播、连接与 DFU。ESP 合并双射频观测，保持原有持久接管和重传规则。平台按照已上报的服务 UUID 和规则自动连接。未取得对应能力时不下发相关动作。
- [ESP 与平台](../server/docs/gateway-protocol.md)维持现有消息。`availableCapabilities` 取签名、ESP 实现、板级验证和相关 nRF 能力的交集。R4B 首份有效报告前为空。任务创建使用最近一次交集。HTTP 拉取、MQTT 首次下发和 Wi-Fi 凭据领取要求平台收到能力报告不足 90 s，沿用在线窗口。缺失、过期或能力撤回时暂缓，恢复后按原任务有效期继续。已发送任务仍按原身份处理结果与重试。
- `NETWORK_ETHERNET` 代表驱动和授权允许使用网口。`activeInterface` 是最近上报的活动上行。二者都不能证明 PoE 正在供电。控制器初始化失败只允许使用原配置已启用且列入 `uplinkOrder` 的 Wi-Fi。无可用上行时保留本地恢复入口，不擅自改写目标。
- 网络表单支持单网口、单 Wi-Fi 和双上行。候选基于 `desiredLocalNetwork` 合并。无能力接口仅允许禁用占位，所有启用接口都要具备能力。平台确认仍需对应探测结果。平台显示最近一次运行报告，真实状态变化到下一次上报之间存在延迟。切换首选路由、密码投递和本地覆盖冲突沿用[配网协议](esp32s3-network-provisioning.md)。

## 五、验证与交接

本轮代码提交为 [8ee57ce](https://github.com/lyndon0728/ble-gateway-manager/commit/8ee57cec8c17e5df8ccdb088b6abbd03310850a7)。以本地实际构建的 ESP 0.3.1 应用做离线打包，使用一次性测试密钥分别签署 R4B、缺失硬件清单和 R4 三种样本。三份签名及镜像 SHA-256 均验证通过，管理端的制品筛选仅允许 R4B 样本，生成 `component=GATEWAY`。未上传测试密钥、制品或向设备投递。

[ESP 验证记录](../firmware/esp32s3/VALIDATION.md)和 [nRF 验证记录](../firmware/nrf54l15/VALIDATION.md)分别记录本地结果。平台执行 Go 全量测试、前端输入测试与生产构建，浏览器用模拟 API 核对 R4B 展示、单网口和 nRF 任务。重点回归见[能力与镜像测试](../server/internal/platform/gw32_r4b_test.go)和[网络测试](../server/internal/platform/gw32_network_capabilities_test.go)。

| GitHub Actions | 同一代码提交的结果 |
| --- | --- |
| [ESP32-S3 firmware](https://github.com/lyndon0728/ble-gateway-manager/actions/runs/49560857719) | 主机合同测试、`local-setup-test` 和 `gw32-r4b-poe` 两套目标编译全部通过 |
| [Server CI](https://github.com/lyndon0728/ble-gateway-manager/actions/runs/49560857516) | 容器构建、Ubuntu 和 Windows 均通过，包含 Go 竞态检查、协议进程联调、浏览器与测试环境真实 API 集成。CI 使用测试夹具，未连接实体网关 |

实物交给测试人员按 [R4B 补充用例](manual-tests/r4b-poe.md)和[人工测试总册](gateway-manual-test-plan.md)执行。尚无板上烧录、射频、供电、真实联网或双组件升级通过记录。
