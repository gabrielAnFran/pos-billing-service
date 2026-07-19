package mp

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func sign(secret, dataID, requestID, ts string) string {
	manifest := fmt.Sprintf("id:%s;request-id:%s;ts:%s;", dataID, requestID, ts)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(manifest))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestVerifySignature_Valid(t *testing.T) {
	secret := "s3cr3t"
	dataID := "12345"
	requestID := "req-1"
	ts := "1700000000"
	v1 := sign(secret, dataID, requestID, ts)
	header := fmt.Sprintf("ts=%s,v1=%s", ts, v1)

	assert.True(t, VerifySignature(secret, header, requestID, dataID))
}

func TestVerifySignature_Invalid(t *testing.T) {
	secret := "s3cr3t"
	dataID := "12345"
	requestID := "req-1"
	ts := "1700000000"
	header := fmt.Sprintf("ts=%s,v1=%s", ts, "deadbeef")

	assert.False(t, VerifySignature(secret, header, requestID, dataID))
}

func TestVerifySignature_WrongSecret(t *testing.T) {
	dataID := "12345"
	requestID := "req-1"
	ts := "1700000000"
	v1 := sign("other-secret", dataID, requestID, ts)
	header := fmt.Sprintf("ts=%s,v1=%s", ts, v1)

	assert.False(t, VerifySignature("s3cr3t", header, requestID, dataID))
}

func TestVerifySignature_EmptySecretBypasses(t *testing.T) {
	assert.True(t, VerifySignature("", "ts=1,v1=bogus", "req-1", "12345"))
	assert.True(t, VerifySignature("", "", "req-1", "12345"))
}

func TestVerifySignature_MalformedHeader(t *testing.T) {
	assert.False(t, VerifySignature("s3cr3t", "not-a-valid-header", "req-1", "12345"))
}
