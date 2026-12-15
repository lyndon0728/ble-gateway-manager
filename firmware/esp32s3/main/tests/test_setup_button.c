#include "../gw_setup_button.h"
#include <assert.h>
#include <stdio.h>

int main(void) {
  gw_setup_button_t key = {0};
  /* A short to ground at boot, or a key held through OTA, is not a press. */
  assert(!gw_setup_button_update(&key, true, 0));
  assert(!gw_setup_button_update(&key, true, 8000));
  assert(!gw_setup_button_update(&key, false, 8050));
  assert(!gw_setup_button_update(&key, true, 8100));
  assert(!gw_setup_button_update(&key, true, 12000));
  assert(!gw_setup_button_update(&key, false, 13000));
  assert(!gw_setup_button_update(&key, false, 13100));
  assert(!gw_setup_button_update(&key, true, 13200));
  assert(!gw_setup_button_update(&key, true, 16199));
  assert(gw_setup_button_update(&key, true, 16200));
  assert(!gw_setup_button_update(&key, true, 700000));
  assert(!gw_setup_button_update(&key, false, 700050));
  assert(!gw_setup_button_update(&key, true, 700100));
  assert(!gw_setup_button_update(&key, true, 704000));
  assert(!gw_setup_button_update(&key, false, 704050));
  assert(!gw_setup_button_update(&key, false, 704150));
  assert(!gw_setup_button_update(&key, true, 704200));
  assert(!gw_setup_button_update(&key, false, 705200));
  assert(!gw_setup_button_update(&key, true, 706200));
  assert(!gw_setup_button_update(&key, true, 708200));
  assert(gw_setup_button_update(&key, true, 709200));
  puts("PASS: SW1 boot hold, 3 s press, debounce, release and re-arm");
  return 0;
}
