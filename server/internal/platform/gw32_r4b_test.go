package platform

import (
	"strings"
	"testing"
)

func TestR4BRuntimeLossAndDispatch(t *testing.T) {
	a, actor := gw32Fixture(t)
	ctx := t.Context()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := a.Management.ExecContext(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("UPDATE gateways SET hardware_version='R4B' WHERE gateway_id='gw_test'")
	create := func(key string) error {
		_, err := gw32TryTask(a, actor, key, "gw_test", "GATT_CONNECT", gw32ConnectionParams())
		return err
	}
	if err := create("before-report"); err == nil {
		t.Fatal("signed capabilities alone permitted R4B operation")
	}
	caps := []any{"GW32_CONTROL_PROFILE_1", "GATT_CONNECT", "NRF54_BLE_GATT_CENTRAL"}
	exec("INSERT INTO gateway_runtime_capabilities(gateway_id,report_json,available_json,received_at_ms) VALUES('gw_test','{}',?,?)", encode(caps), Now())
	if err := create("connect"); err != nil {
		t.Fatal(err)
	}
	exec("UPDATE gateway_runtime_capabilities SET available_json=?", encode(caps[:2]))
	pull := func(want int) {
		t.Helper()
		items, err := a.PullCommands(ctx, "gw_test")
		if err != nil || len(items) != want {
			t.Fatalf("want %d commands, got %v, %v", want, items, err)
		}
	}
	pull(0)
	// MQTT must not acquire a lease while the controller is unavailable.
	if err := a.dispatchControl(ctx); err != nil {
		t.Fatal(err)
	}
	var attempts int
	if err := a.Management.QueryRow("SELECT attempts FROM command_outbox WHERE kind='command'").Scan(&attempts); err != nil || attempts != 0 {
		t.Fatal("withheld command incorrectly counted as sent", attempts, err)
	}
	exec("UPDATE command_outbox SET next_attempt_at_ms=0")
	exec("UPDATE gateway_runtime_capabilities SET available_json=?,received_at_ms=?", encode(caps), Now()-91000)
	pull(0)
	exec("UPDATE gateway_runtime_capabilities SET received_at_ms=?", Now())
	pull(1)
	pull(0)
}

func TestR4BFirmwareBoardBinding(t *testing.T) {
	a, _ := controlFixture(t)
	g := map[string]any{"model": "GW32I33V2", "hardwareVersion": "R4B", "firmwareVersion": "0.3.0"}
	m := nrf54Metadata()
	delete(m, "hardwareVersions")
	nrf54Artifact(t, a, m)
	for _, component := range []string{"GATEWAY", "NRF54"} {
		m["component"] = component
		m["imageFormat"] = "ESP_IDF_APP_BIN"
		if component == "NRF54" {
			m["imageFormat"] = "MCUBOOT_SIGNED_BIN"
		}
		for _, tc := range []struct {
			versions []any
			ok       bool
		}{
			{nil, false}, {[]any{}, false}, {[]any{"R4", "TENT R3"}, false}, {[]any{"R4B"}, true},
		} {
			delete(m, "hardwareVersions")
			if tc.versions != nil {
				m["hardwareVersions"] = tc.versions
			}
			if _, err := a.Management.Exec("UPDATE artifacts SET compatibility_json=? WHERE artifact_id='nrf54_image'", encode(m)); err != nil {
				t.Fatal(err)
			}
			err := a.checkFirmwareComponent(t.Context(), a.Management, "nrf54_image", g, "2.0", component)
			if (err == nil) != tc.ok || err != nil && !strings.Contains(err.Error(), "hardware") {
				t.Fatalf("%s %v: %v", component, tc.versions, err)
			}
		}
	}
	delete(m, "hardwareVersions")
	g["hardwareVersion"] = "1"
	if !firmwareTargetMatches(m, g) {
		t.Fatal("legacy signed image stopped matching the original hardware")
	}
}
