package main

type SubExtra struct {
	Remark  string
	Proxies []interface{}
}

func mergeSubscriptions(config map[string]interface{}, extras []SubExtra) map[string]interface{} {
	if len(extras) == 0 {
		return config
	}

	mainProxies, _ := config["proxies"].([]interface{})
	mainGroups, _ := config["proxy-groups"].([]interface{})

	subGroupNames := make(map[string]bool, len(extras))
	var newSubGroups []interface{}

	for _, ex := range extras {
		subGroupNames[ex.Remark] = true
		mainProxies = append(mainProxies, ex.Proxies...)

		proxyNames := extractProxyNames(ex.Proxies)
		newSubGroups = append(newSubGroups, map[string]interface{}{
			"name":    ex.Remark,
			"type":    "select",
			"proxies": proxyNames,
		})
	}

	// [orig[0], sub1, sub2, ..., orig[1], orig[2], ...]
	merged := make([]interface{}, 0, len(mainGroups)+len(newSubGroups))
	if len(mainGroups) > 0 {
		merged = append(merged, mainGroups[0])
	}
	merged = append(merged, newSubGroups...)
	if len(mainGroups) > 1 {
		merged = append(merged, mainGroups[1:]...)
	}

	allGroupNames := make(map[string]bool, len(merged))
	for _, g := range merged {
		if gm, ok := g.(map[string]interface{}); ok {
			if name, ok := gm["name"].(string); ok {
				allGroupNames[name] = true
			}
		}
	}

	remarkNames := make([]interface{}, 0, len(extras))
	for _, ex := range extras {
		remarkNames = append(remarkNames, ex.Remark)
	}

	for i, g := range merged {
		gm, ok := g.(map[string]interface{})
		if !ok {
			continue
		}
		name, _ := gm["name"].(string)
		if subGroupNames[name] {
			continue
		}
		proxies, _ := gm["proxies"].([]interface{})

		lastGroupIdx := -1
		for j, p := range proxies {
			if s, ok := p.(string); ok && allGroupNames[s] {
				lastGroupIdx = j
			}
		}

		if lastGroupIdx == -1 {
			gm["proxies"] = append(remarkNames, proxies...)
		} else {
			insertAt := lastGroupIdx + 1
			result := make([]interface{}, 0, len(proxies)+len(remarkNames))
			result = append(result, proxies[:insertAt]...)
			result = append(result, remarkNames...)
			result = append(result, proxies[insertAt:]...)
			gm["proxies"] = result
		}
		merged[i] = gm
	}

	config["proxies"] = mainProxies
	config["proxy-groups"] = merged

	return config
}

func extractProxyNames(proxies []interface{}) []interface{} {
	names := make([]interface{}, 0, len(proxies))
	for _, p := range proxies {
		pm, ok := p.(map[string]interface{})
		if !ok {
			continue
		}
		if name, ok := pm["name"].(string); ok {
			names = append(names, name)
		}
	}
	return names
}
