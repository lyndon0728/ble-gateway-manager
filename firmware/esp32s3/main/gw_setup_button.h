#pragma once

#include <stdbool.h>
#include <stdint.h>

/* Zero initialization waits for a stable release, including after a reset.
 * One long press produces one attempt, even if opening the window fails. */
typedef struct {
  uint64_t since;
  bool armed;
  bool timing;
} gw_setup_button_t;

static inline bool gw_setup_button_update(gw_setup_button_t *button, bool down,
                                          uint64_t now_ms) {
  if (button->armed != down) {
    button->timing = false;
    return false;
  }
  if (!button->timing) {
    button->since = now_ms;
    button->timing = true;
    return false;
  }
  if (now_ms - button->since < (down ? 3000u : 100u))
    return false;
  button->timing = false;
  button->armed = !down;
  return down;
}
