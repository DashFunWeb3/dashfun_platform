package tools

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

func GenerateSignedToken(data map[string]string, secret string) string {
	var keys []string
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var baseStrings []string
	for _, k := range keys {
		baseStrings = append(baseStrings, fmt.Sprintf("%s=%s", k, data[k]))
	}

	//log.Printf("baseStrings: %v", baseStrings)

	dataCheckString := strings.Join(baseStrings, "\n")

	// SHA256(bot_token) 作为密钥
	secretKey := sha256.Sum256([]byte(secret))

	// HMAC-SHA256 签名
	mac := hmac.New(sha256.New, secretKey[:])
	mac.Write([]byte(dataCheckString))
	expectedMAC := mac.Sum(nil)
	expectedHash := hex.EncodeToString(expectedMAC)

	return expectedHash

	// 2. HMAC-SHA256 签名
	//h := hmac.New(sha256.New, []byte(secret))
	//h.Write([]byte(dataCheckString))
	//return hex.EncodeToString(h.Sum(nil))
}

func VerifySignedToken(data map[string]string, secret string, hash string) bool {
	// 1. 生成签名
	signature := GenerateSignedToken(data, secret)

	// 2. 比较签名
	if signature != hash {
		return false
	}
	return true
}
