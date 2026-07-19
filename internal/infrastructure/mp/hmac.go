package mp

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"strings"
)

// VerifySignature implements Mercado Pago's webhook HMAC-SHA256 scheme:
// the x-signature header carries "ts=<unix>,v1=<hex hmac>" and the signed
// manifest is "id:{data.id};request-id:{x-request-id};ts:{ts};".
// If secret is empty (local/mock mode), verification is skipped.
func VerifySignature(secret, xSignatureHeader, xRequestIDHeader, dataID string) bool {
	if secret == "" {
		slog.Warn("MP webhook signature verification disabled: no secret configured")
		return true
	}

	ts, v1, ok := parseSignatureHeader(xSignatureHeader)
	if !ok {
		return false
	}

	manifest := fmt.Sprintf("id:%s;request-id:%s;ts:%s;", dataID, xRequestIDHeader, ts)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(manifest))
	expected := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(expected), []byte(v1))
}

func parseSignatureHeader(header string) (ts, v1 string, ok bool) {
	for _, part := range strings.Split(header, ",") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch strings.TrimSpace(kv[0]) {
		case "ts":
			ts = strings.TrimSpace(kv[1])
		case "v1":
			v1 = strings.TrimSpace(kv[1])
		}
	}
	return ts, v1, ts != "" && v1 != ""
}
