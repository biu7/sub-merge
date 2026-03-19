package main

import (
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

var httpClient = &http.Client{Timeout: 30 * time.Second}

func handleMerge(c *gin.Context) {
	mainURL := c.Query("main")
	if mainURL == "" {
		c.String(http.StatusBadRequest, "missing 'main' parameter")
		return
	}

	subs := c.QueryArray("sub")
	ignoreFailed := c.DefaultQuery("ignore_failed", "true") != "false"
	ua := c.DefaultQuery("ua", "clash-verge/v2.0")

	log.Printf("[merge] main=%s, subs=%d, ignore_failed=%v, ua=%s", mainURL, len(subs), ignoreFailed, ua)

	mainBody, err := fetchWithCache(mainURL, cacheMain, ua)
	if err != nil {
		log.Printf("[merge] fetch main failed: %v", err)
		c.String(http.StatusBadGateway, "failed to fetch main subscription: %v", err)
		return
	}
	log.Printf("[merge] main fetched, %d bytes", len(mainBody))

	if len(subs) == 0 {
		c.Data(http.StatusOK, "text/yaml; charset=utf-8", mainBody)
		return
	}

	var mainConfig map[string]interface{}
	if err := yaml.Unmarshal(mainBody, &mainConfig); err != nil {
		log.Printf("[merge] parse main yaml failed: %v", err)
		c.String(http.StatusInternalServerError, "failed to parse main subscription: %v", err)
		return
	}

	var extras []SubExtra
	for _, raw := range subs {
		remark, url, ok := parseSubParam(raw)
		if !ok {
			c.String(http.StatusBadRequest, "invalid 'sub' format, expected 'remark|url', got: %s", raw)
			return
		}

		log.Printf("[merge] fetching sub '%s': %s", remark, url)
		body, err := fetchWithCache(url, cacheSub, ua)
		if err != nil {
			log.Printf("[merge] fetch sub '%s' failed: %v", remark, err)
			if ignoreFailed {
				continue
			}
			c.String(http.StatusBadGateway, "failed to fetch subscription '%s': %v", remark, err)
			return
		}
		log.Printf("[merge] sub '%s' fetched, %d bytes", remark, len(body))

		body = tryBase64Decode(body)

		var subConfig map[string]interface{}
		if err := yaml.Unmarshal(body, &subConfig); err != nil {
			log.Printf("[merge] parse sub '%s' yaml failed: %v, content prefix: %s", remark, err, contentPreview(body, 200))
			if ignoreFailed {
				continue
			}
			c.String(http.StatusInternalServerError, "failed to parse subscription '%s': not a valid Clash YAML config", remark)
			return
		}

		proxies, _ := subConfig["proxies"].([]interface{})
		if len(proxies) == 0 {
			log.Printf("[merge] sub '%s' has no proxies", remark)
			if ignoreFailed {
				continue
			}
			c.String(http.StatusBadGateway, "no proxies in subscription '%s'", remark)
			return
		}

		log.Printf("[merge] sub '%s' ok, %d proxies", remark, len(proxies))
		extras = append(extras, SubExtra{Remark: remark, Proxies: proxies})
	}

	merged := mergeSubscriptions(mainConfig, extras)

	result, err := yaml.Marshal(merged)
	if err != nil {
		c.String(http.StatusInternalServerError, "failed to marshal result: %v", err)
		return
	}

	log.Printf("[merge] done, output %d bytes, %d subs merged", len(result), len(extras))
	c.Data(http.StatusOK, "text/yaml; charset=utf-8", result)
}

func parseSubParam(raw string) (remark, url string, ok bool) {
	idx := strings.Index(raw, "|")
	if idx <= 0 || idx == len(raw)-1 {
		return "", "", false
	}
	return raw[:idx], raw[idx+1:], true
}

// tryBase64Decode attempts to base64-decode the content.
// Many subscription providers return base64-encoded data;
// if decoding succeeds and the result looks like text, use the decoded version.
func tryBase64Decode(data []byte) []byte {
	s := strings.TrimSpace(string(data))
	decoded, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(s)
	}
	if err != nil {
		return data
	}
	for _, b := range decoded[:min(len(decoded), 256)] {
		if b < 0x09 || (b > 0x0d && b < 0x20) {
			return data
		}
	}
	log.Printf("[merge] base64 decoded %d -> %d bytes", len(data), len(decoded))
	return decoded
}

func contentPreview(data []byte, maxLen int) string {
	s := string(data)
	if len(s) > maxLen {
		s = s[:maxLen] + "..."
	}
	return s
}

func fetchURL(url, ua string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", ua)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}
