#pragma once

#include <stdbool.h>
#include <string.h>

#define GW_R4B_MODEL "GW32I33V2"
#define GW_R4B_HARDWARE "R4B"

static inline bool gw_board_is_r4b_poe(const char *model, const char *hardware) {
  return model && hardware && !strcmp(model, GW_R4B_MODEL) &&
         !strcmp(hardware, GW_R4B_HARDWARE);
}
