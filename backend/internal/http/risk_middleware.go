package http

import (
	"strings"

	"github.com/gin-gonic/gin"

	riskservice "mysso/backend/internal/service/risk"
)

const clientRiskContextKey = "client_risk"

const (
	maxClientRiskHeaderLength = 1024
	maxClientRiskSignals      = 16
	maxClientRiskSignalLength = 64
	maxClientFingerprintLen   = 128
)

func riskHeaderMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		signals := splitHeaderList(c.GetHeader("X-Device-Risk-Signals"))
		clientType := strings.TrimSpace(c.GetHeader("X-Client-Type"))
		if clientType == "" {
			clientType = "web"
		}
		c.Set(clientRiskContextKey, riskservice.ClientInfo{
			Fingerprint: trimHeader(c.GetHeader("X-Device-Fingerprint"), maxClientFingerprintLen),
			Signals:     signals,
			ClientType:  clientType,
			UserAgent:   c.Request.UserAgent(),
		})
		c.Next()
	}
}

func getClientRisk(c *gin.Context) riskservice.ClientInfo {
	value, _ := c.Get(clientRiskContextKey)
	client, _ := value.(riskservice.ClientInfo)
	if strings.TrimSpace(client.ClientType) == "" {
		client.ClientType = "web"
	}
	client.UserAgent = c.Request.UserAgent()
	return client
}

func clientRiskWithServerDevice(c *gin.Context, deviceID string) riskservice.ClientInfo {
	client := getClientRisk(c)
	serverDeviceID := strings.TrimSpace(deviceID)
	if strings.EqualFold(strings.TrimSpace(client.ClientType), "web") {
		client.Fingerprint = serverDeviceID
		return client
	}
	// Non-web X-Client-Type headers on HTTP requests without verified asymmetric device keys
	// cannot assert a trusted browser fingerprint directly.
	rawFP := strings.TrimSpace(client.Fingerprint)
	if rawFP == "" {
		if serverDeviceID != "" {
			client.Fingerprint = "unverified:" + serverDeviceID
		}
	} else if !strings.HasPrefix(rawFP, "unverified:") {
		client.Fingerprint = "unverified:" + rawFP
	}
	return client
}

func splitHeaderList(raw string) []string {
	raw = trimHeader(raw, maxClientRiskHeaderLength)
	if raw == "" {
		return nil
	}
	parts := strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ';' || r == ' ' })
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		part = sanitizeRiskSignal(part)
		if part != "" && knownClientRiskSignal(part) {
			items = append(items, part)
		}
		if len(items) >= maxClientRiskSignals {
			break
		}
	}
	return items
}

func trimHeader(raw string, maxLen int) string {
	value := strings.TrimSpace(raw)
	if maxLen > 0 && len(value) > maxLen {
		value = value[:maxLen]
	}
	return value
}

func sanitizeRiskSignal(raw string) string {
	value := trimHeader(raw, maxClientRiskSignalLength)
	for _, r := range value {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' || r == '-' || r == ':' {
			continue
		}
		return ""
	}
	return value
}

func knownClientRiskSignal(signal string) bool {
	return riskservice.IsKnownClientSignal(signal)
}
