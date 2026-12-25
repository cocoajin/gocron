package models

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// 单次 Argon2id 计算使用 64 MiB，登录、安装和改密共用并发上限。
var passwordHashSlots = make(chan struct{}, 2)

func derivePasswordHash(password string, salt []byte) []byte {
	passwordHashSlots <- struct{}{}
	defer func() { <-passwordHashSlots }()
	return argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32)
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := derivePasswordHash(password, salt)
	encode := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$%s", encode(salt), encode(hash)), nil
}

func verifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" || parts[3] != "m=65536,t=3,p=2" {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) != 16 {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expected) != 32 {
		return false
	}
	actual := derivePasswordHash(password, salt)
	return subtle.ConstantTimeCompare(actual, expected) == 1
}
