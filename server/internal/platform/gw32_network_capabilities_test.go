package platform

import (
	"errors"
	"strings"
	"testing"
)

func singleUplinkNetwork(uplink string) map[string]any {
	n := testNetwork()
	n["uplinkOrder"] = []any{uplink}
	disabled := "ethernet"
	if uplink == "ETHERNET" {
		disabled = "wifiSta"
	}
	n[disabled] = map[string]any{"enabled": false, "ipv4": map[string]any{"mode": "DHCP"}}
	return n
}

func TestGW32NetworkSingleInterfaceAndDisabledPlaceholders(t *testing.T) {
	a, _ := networkFixture(t)
	tx, err := a.Management.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	g, err := a.gatewayView(t.Context(), tx, "gw_test")
	if err != nil {
		t.Fatal(err)
	}
	for _, uplink := range []string{"WIFI_STA", "ETHERNET"} {
		t.Run(uplink, func(t *testing.T) {
			g["availableCapabilities"] = []any{"GW32_CONTROL_PROFILE_1", "CONFIGURE", "NETWORK_" + uplink}
			check := func(candidate map[string]any, allowed bool) {
				t.Helper()
				err := a.validateGatewayConfiguration(t.Context(), tx, g, map[string]any{"network": candidate})
				var api *APIError
				if allowed && err != nil || !allowed && (!errors.As(err, &api) || api.Code != "CAPABILITY_UNSUPPORTED") {
					t.Fatalf("allowed=%t candidate=%v error=%v", allowed, candidate, err)
				}
			}
			n := singleUplinkNetwork(uplink)
			check(n, true)
			// The second interface is enabled but is not in uplinkOrder.
			dual := testNetwork()
			dual["uplinkOrder"] = []any{uplink}
			check(dual, false)
			if uplink == "ETHERNET" {
				Obj(n, "wifiSta")["credentialRef"] = "local-key"
			} else {
				Obj(n, "ethernet")["ipv4"] = map[string]any{"mode": "STATIC", "address": "192.168.5.9", "gateway": "192.168.5.1", "prefixLength": 24, "dns": []any{"192.168.5.1"}}
			}
			check(n, false)
		})
	}
}

func TestGW32NetworkPatchBindsReportedRouteAcrossLaterReports(t *testing.T) {
	a, actor := networkFixture(t)
	report := func(gen, uplink string) {
		t.Helper()
		state := testNetworkState(gen, false)
		state["desiredLocalNetwork"] = singleUplinkNetwork(uplink)
		state["actualNetwork"] = singleUplinkNetwork(uplink)
		state["activeInterface"] = uplink
		w, _ := networkRequest(t, a, "", "gw_test", "PUT", "/api/v1/gateway-network-state", state, nil)
		networkWant(t, w, 200)
	}
	report("1", "WIFI_STA")
	patch := map[string]any{"wifiSta": map[string]any{"ipv4": map[string]any{"mode": "DHCP"}}}
	req := map[string]any{"gatewayId": "gw_test", "type": "CONFIGURE", "parameters": map[string]any{"configuration": map[string]any{"network": patch}, "expectedReportedRevision": 0}, "expiresAt": Timestamp(Now() + 60000)}
	headers := map[string]string{"Idempotency-Key": "wifi-implicit-order"}
	w, task := networkRequest(t, a, actor, "", "POST", "/api/v1/tasks", req, headers)
	networkWant(t, w, 202)
	commands, err := a.PullCommands(t.Context(), "gw_test")
	if err != nil || len(commands) != 1 {
		t.Fatal(commands, err)
	}
	cmd := commands[0].(map[string]any)
	params := Obj(cmd, "parameters")
	config := Obj(params, "configuration")
	order := List(Obj(config, "network"), "uplinkOrder")
	if len(order) != 1 || order[0] != "WIFI_STA" || Str(cmd, "requestDigest") != Hash(req) {
		t.Fatalf("wire order or original request digest changed: %v", cmd)
	}
	report("2", "ETHERNET")
	w, replay := networkRequest(t, a, actor, "", "POST", "/api/v1/tasks", req, headers)
	networkWant(t, w, 202)
	if replay["taskId"] != task["taskId"] {
		t.Fatal("retry created a new task")
	}
	id := Str(task, "taskId")
	send := func(r map[string]any, accept bool) {
		t.Helper()
		ack, err := a.AcceptTaskResults(t.Context(), "gw_test", controlBatch(a, "gw_test", r))
		if err != nil || (controlAckStatus(ack) == "ACCEPTED") != accept {
			t.Fatalf("accept=%t ack=%v error=%v", accept, ack, err)
		}
	}
	probe := func(iface string, seq int64) {
		t.Helper()
		send(controlResult(id, "proof_"+iface, seq, "EXECUTING", "NONE", map[string]any{"networkProbe": map[string]any{"interface": iface, "candidateRevision": params["desiredRevision"], "linkReady": true, "ipReady": true, "dnsReady": true, "tlsReady": true}}), true)
	}
	success := controlResult(id, "wifi_verified", 3, "SUCCEEDED", "VERIFIED", map[string]any{"configuration": config, "reportedConfigurationRevision": params["desiredRevision"]})
	probe("ETHERNET", 1)
	send(success, false)
	probe("WIFI_STA", 2)
	send(success, true)
}

func TestGW32NetworkReconciliationChecksReportedInterfaces(t *testing.T) {
	a, actor := networkFixture(t)
	caps := []any{"CONFIGURE", "GW32_CONTROL_PROFILE_1", "NETWORK_WIFI_STA"}
	if _, err := a.Management.Exec("UPDATE gateways SET capabilities_json=? WHERE gateway_id='gw_test'", encode(caps)); err != nil {
		t.Fatal(err)
	}
	state := testNetworkState("1", true)
	Obj(state, "desiredLocalNetwork")["uplinkOrder"] = []any{"WIFI_STA"}
	w, _ := networkRequest(t, a, "", "gw_test", "PUT", "/api/v1/gateway-network-state", state, nil)
	networkWant(t, w, 200)
	path := "/api/v1/gateways/gw_test/network-"
	w, view := networkRequest(t, a, actor, "", "GET", path+"state", nil, nil)
	networkWant(t, w, 200)
	body := map[string]any{"action": "ADOPT_LOCAL", "expectedNetworkGeneration": "1", "snapshotId": view["snapshotId"], "expiresAt": Timestamp(Now() + 60000)}
	headers := map[string]string{"If-Match": w.Header().Get("ETag"), "Idempotency-Key": "adopt-unsupported-eth"}
	w, _ = networkRequest(t, a, actor, "", "POST", path+"reconciliation", body, headers)
	networkWant(t, w, 422)
	body["action"] = "APPLY_PLATFORM"
	body["network"] = singleUplinkNetwork("WIFI_STA")
	headers["Idempotency-Key"] = "apply-wifi-only"
	w, _ = networkRequest(t, a, actor, "", "POST", path+"reconciliation", body, headers)
	networkWant(t, w, 202)
}

func TestGW32NetworkRuntimeDenialPausesCredentialDelivery(t *testing.T) {
	a, actor := networkFixture(t)
	path := "/api/v1/gateways/gw_test/network-credentials"
	secret := "test-wifi-passphrase"
	body := map[string]any{"ssid": "site", "security": "WPA2_PSK", "password": secret}
	// A legacy model without a runtime report retains the existing API.
	if _, err := a.Management.Exec("UPDATE gateways SET capabilities_json=? WHERE gateway_id='gw_test'", encode([]any{"CONFIGURE"})); err != nil {
		t.Fatal(err)
	}
	w, _ := networkRequest(t, a, actor, "", "POST", path, body, map[string]string{"Idempotency-Key": "queued-wifi"})
	networkWant(t, w, 201)
	setRuntime := func(caps ...string) {
		t.Helper()
		_, err := a.Management.Exec("INSERT OR REPLACE INTO gateway_runtime_capabilities(gateway_id,report_json,available_json,received_at_ms) VALUES('gw_test','{}',?,?)", encode(caps), Now())
		if err != nil {
			t.Fatal(err)
		}
	}
	setRuntime("CONFIGURE", "NETWORK_ETHERNET")
	w, _ = networkRequest(t, a, actor, "", "POST", path, body, map[string]string{"Idempotency-Key": "blocked-wifi"})
	networkWant(t, w, 422)
	pending := func(want int) {
		t.Helper()
		w, response := networkRequest(t, a, "", "gw_test", "GET", "/api/v1/gateway-network-credentials/pending", nil, nil)
		networkWant(t, w, 200)
		if len(List(response, "items")) != want || strings.Contains(w.Body.String(), secret) != (want > 0) {
			t.Fatalf("unexpected credential visibility, wanted %d", want)
		}
	}
	pending(0)
	integrationCaps(t, a, "NETWORK_WIFI_STA")
	setRuntime("CONFIGURE", "NETWORK_WIFI_STA")
	pending(1)
	if _, err := a.Management.Exec("UPDATE gateways SET hardware_version='R4B' WHERE gateway_id='gw_test'"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Management.Exec("UPDATE gateway_runtime_capabilities SET received_at_ms=?", Now()-91000); err != nil {
		t.Fatal(err)
	}
	pending(0)
	setRuntime("CONFIGURE", "NETWORK_WIFI_STA")
	pending(1)
}
