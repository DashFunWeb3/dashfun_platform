package common

import (
	"crypto/rand"
	"encoding/hex"
	"testing"
)

// TestCommonHMacSHA256 生成HmacSHA256签名
func TestCommonHMacSHA256(t *testing.T) {
	b := make([]byte, 32) // 256-bit
	rand.Read(b)
	secret := hex.EncodeToString(b)
	t.Logf("secret: %s", secret)
}
