package main

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestMergeSubscriptions_NoExtras(t *testing.T) {
	config := map[string]interface{}{
		"proxies":      []interface{}{map[string]interface{}{"name": "p1", "type": "ss"}},
		"proxy-groups": []interface{}{map[string]interface{}{"name": "G1", "type": "select", "proxies": []interface{}{"p1"}}},
	}
	result := mergeSubscriptions(config, nil)
	groups := result["proxy-groups"].([]interface{})
	if len(groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(groups))
	}
}

func TestMergeSubscriptions_SingleExtra(t *testing.T) {
	config := map[string]interface{}{
		"proxies": []interface{}{
			map[string]interface{}{"name": "p1", "type": "ss"},
		},
		"proxy-groups": []interface{}{
			map[string]interface{}{"name": "Auto", "type": "url-test", "proxies": []interface{}{"p1"}},
			map[string]interface{}{"name": "Manual", "type": "select", "proxies": []interface{}{"p1"}},
		},
	}

	extras := []SubExtra{{
		Remark: "Airport-B",
		Proxies: []interface{}{
			map[string]interface{}{"name": "b1", "type": "vmess"},
			map[string]interface{}{"name": "b2", "type": "vmess"},
		},
	}}

	result := mergeSubscriptions(config, extras)

	proxies := result["proxies"].([]interface{})
	if len(proxies) != 3 {
		t.Fatalf("expected 3 proxies, got %d", len(proxies))
	}

	groups := result["proxy-groups"].([]interface{})
	if len(groups) != 3 {
		t.Fatalf("expected 3 groups, got %d", len(groups))
	}

	// position 0 should still be Auto
	g0 := groups[0].(map[string]interface{})
	if g0["name"] != "Auto" {
		t.Errorf("expected group[0] = Auto, got %v", g0["name"])
	}

	// position 1 should be Airport-B
	g1 := groups[1].(map[string]interface{})
	if g1["name"] != "Airport-B" {
		t.Errorf("expected group[1] = Airport-B, got %v", g1["name"])
	}
	subProxies := g1["proxies"].([]interface{})
	if len(subProxies) != 2 || subProxies[0] != "b1" || subProxies[1] != "b2" {
		t.Errorf("unexpected sub group proxies: %v", subProxies)
	}

	// position 2 should be Manual
	g2 := groups[2].(map[string]interface{})
	if g2["name"] != "Manual" {
		t.Errorf("expected group[2] = Manual, got %v", g2["name"])
	}

	// original groups have no group refs, so sub names go first
	autoProxies := g0["proxies"].([]interface{})
	if autoProxies[0] != "Airport-B" {
		t.Errorf("expected first proxy in Auto = Airport-B, got %v", autoProxies)
	}

	manualProxies := g2["proxies"].([]interface{})
	if manualProxies[0] != "Airport-B" {
		t.Errorf("expected first proxy in Manual = Airport-B, got %v", manualProxies)
	}
}

func TestMergeSubscriptions_MultipleExtras(t *testing.T) {
	config := map[string]interface{}{
		"proxies": []interface{}{
			map[string]interface{}{"name": "p1", "type": "ss"},
		},
		"proxy-groups": []interface{}{
			map[string]interface{}{"name": "Main", "type": "select", "proxies": []interface{}{"p1"}},
			map[string]interface{}{"name": "Streaming", "type": "select", "proxies": []interface{}{"p1"}},
		},
	}

	extras := []SubExtra{
		{Remark: "Sub-A", Proxies: []interface{}{map[string]interface{}{"name": "a1", "type": "vmess"}}},
		{Remark: "Sub-B", Proxies: []interface{}{map[string]interface{}{"name": "b1", "type": "trojan"}}},
	}

	result := mergeSubscriptions(config, extras)

	groups := result["proxy-groups"].([]interface{})
	if len(groups) != 4 {
		t.Fatalf("expected 4 groups, got %d", len(groups))
	}

	names := make([]string, len(groups))
	for i, g := range groups {
		names[i] = g.(map[string]interface{})["name"].(string)
	}

	expected := []string{"Main", "Sub-A", "Sub-B", "Streaming"}
	for i, e := range expected {
		if names[i] != e {
			t.Errorf("group[%d] expected %s, got %s", i, e, names[i])
		}
	}

	// Sub-A should NOT contain "Sub-B" and vice versa
	subA := groups[1].(map[string]interface{})
	for _, p := range subA["proxies"].([]interface{}) {
		if p == "Sub-B" {
			t.Error("Sub-A should not contain Sub-B")
		}
	}

	subB := groups[2].(map[string]interface{})
	for _, p := range subB["proxies"].([]interface{}) {
		if p == "Sub-A" {
			t.Error("Sub-B should not contain Sub-A")
		}
	}

	// Original groups have no group refs, sub names go first
	mainGroup := groups[0].(map[string]interface{})
	mainProxies := mainGroup["proxies"].([]interface{})
	if mainProxies[0] != "Sub-A" || mainProxies[1] != "Sub-B" {
		t.Errorf("expected Main to start with [Sub-A, Sub-B], got %v", mainProxies)
	}
}

func TestMergeSubscriptions_InsertAfterExistingGroups(t *testing.T) {
	config := map[string]interface{}{
		"proxies": []interface{}{
			map[string]interface{}{"name": "p1", "type": "ss"},
		},
		"proxy-groups": []interface{}{
			map[string]interface{}{"name": "Proxy", "type": "select", "proxies": []interface{}{"Auto", "p1"}},
			map[string]interface{}{"name": "Auto", "type": "url-test", "proxies": []interface{}{"p1"}},
		},
	}

	extras := []SubExtra{{
		Remark: "Backup",
		Proxies: []interface{}{
			map[string]interface{}{"name": "b1", "type": "vmess"},
		},
	}}

	result := mergeSubscriptions(config, extras)
	groups := result["proxy-groups"].([]interface{})

	// Proxy has group ref "Auto" → insert after it: [Auto, Backup, p1]
	proxyGroup := groups[0].(map[string]interface{})
	proxies := proxyGroup["proxies"].([]interface{})
	expected := []interface{}{"Auto", "Backup", "p1"}
	if len(proxies) != len(expected) {
		t.Fatalf("Proxy group: expected %v, got %v", expected, proxies)
	}
	for i, e := range expected {
		if proxies[i] != e {
			t.Errorf("Proxy group[%d]: expected %v, got %v", i, e, proxies[i])
		}
	}

	// Auto has no group refs → insert at front: [Backup, p1]
	autoGroup := groups[2].(map[string]interface{})
	autoProxies := autoGroup["proxies"].([]interface{})
	expectedAuto := []interface{}{"Backup", "p1"}
	if len(autoProxies) != len(expectedAuto) {
		t.Fatalf("Auto group: expected %v, got %v", expectedAuto, autoProxies)
	}
	for i, e := range expectedAuto {
		if autoProxies[i] != e {
			t.Errorf("Auto group[%d]: expected %v, got %v", i, e, autoProxies[i])
		}
	}
}

func TestMergeSubscriptions_YAMLRoundTrip(t *testing.T) {
	raw := `
proxies:
  - name: node1
    type: ss
    server: 1.2.3.4
    port: 443
proxy-groups:
  - name: Proxy
    type: select
    proxies:
      - node1
  - name: Auto
    type: url-test
    proxies:
      - node1
rules:
  - DOMAIN,google.com,Proxy
`
	var config map[string]interface{}
	if err := yaml.Unmarshal([]byte(raw), &config); err != nil {
		t.Fatal(err)
	}

	extras := []SubExtra{{
		Remark: "BackupLine",
		Proxies: []interface{}{
			map[string]interface{}{"name": "backup1", "type": "vmess", "server": "5.6.7.8", "port": 443},
		},
	}}

	result := mergeSubscriptions(config, extras)
	out, err := yaml.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}

	var check map[string]interface{}
	if err := yaml.Unmarshal(out, &check); err != nil {
		t.Fatal(err)
	}

	groups := check["proxy-groups"].([]interface{})
	if len(groups) != 3 {
		t.Fatalf("expected 3 groups after roundtrip, got %d", len(groups))
	}

	rules := check["rules"].([]interface{})
	if len(rules) != 1 {
		t.Fatalf("rules should be preserved, got %d", len(rules))
	}
}
