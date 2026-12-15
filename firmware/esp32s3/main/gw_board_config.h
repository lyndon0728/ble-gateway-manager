#pragma once

#include "sdkconfig.h"

/* R4B 88272871 TENT R3. Reject partial or stale overrides before any pin
 * including the two reset signals can be driven. Generic boards are separate. */
#if CONFIG_GW_BOARD_R4B_POE
#if !CONFIG_GW_ETH_ENABLED || CONFIG_GW_ETH_MOSI != 11 || \
    CONFIG_GW_ETH_MISO != 13 || CONFIG_GW_ETH_SCLK != 12 || \
    CONFIG_GW_ETH_CS != 10 || CONFIG_GW_ETH_INT != 14 || CONFIG_GW_ETH_RESET != 4
#error "GW32 R4B requires the CH390H SPI, IRQ and RESET mapping in sdkconfig.gw32-r4b-poe"
#endif
#if CONFIG_GW_SETUP_BUTTON_GPIO != 21 || CONFIG_GW_UART_TX_GPIO != 17 || \
    CONFIG_GW_UART_RX_GPIO != 18 || CONFIG_GW_UART_RTS_GPIO != 15 || \
    CONFIG_GW_UART_CTS_GPIO != 16
#error "GW32 R4B setup button or inter-controller UART mapping differs from the PCB"
#endif
#if CONFIG_GW_NRF_RESET_BOARD_VERIFIED && CONFIG_GW_NRF_RESET_GPIO != 8
#error "GW32 R4B nRF reset must use GPIO8"
#endif
#if !CONFIG_IDF_TARGET_ESP32S3 || !CONFIG_ESPTOOLPY_FLASHSIZE_8MB || \
    !CONFIG_SPIRAM || !CONFIG_SPIRAM_MODE_OCT
#error "GW32 R4B requires ESP32-S3-WROOM-1-N8R8"
#endif
#endif
