package postgres

import (
	"fmt"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type DBSettings interface {
	GetHost() string
	GetUser() string
	GetPassword() string
	GetName() string
	GetPort() uint
}

// SSLModeSettings is optional. Settings that implement it choose the sslmode of
// the connection: disable, allow, prefer, require, verify-ca or verify-full.
// Without it, or with an empty value, the connection uses disable.
type SSLModeSettings interface {
	GetSSLMode() string
}

func Open(dbs DBSettings) gorm.Dialector {
	sslMode := "disable"
	if s, ok := dbs.(SSLModeSettings); ok && s.GetSSLMode() != "" {
		sslMode = s.GetSSLMode()
	}

	return postgres.Open(fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		quote(dbs.GetHost()), quote(dbs.GetUser()), quote(dbs.GetPassword()), quote(dbs.GetName()),
		dbs.GetPort(), quote(sslMode)))
}

// quote writes a value of a keyword/value connection string so that it is read back unchanged.
func quote(value string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(value) + "'"
}
