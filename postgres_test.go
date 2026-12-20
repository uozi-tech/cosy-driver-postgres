package postgres

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"gorm.io/driver/postgres"
)

type DataBase struct {
	User     string
	Password string
	Host     string
	Port     uint
	Name     string
}

func (d *DataBase) GetName() string {
	return d.Name
}

func (d *DataBase) GetHost() string {
	return d.Host
}

func (d *DataBase) GetPassword() string {
	return d.Password
}

func (d *DataBase) GetPort() uint {
	return d.Port
}

func (d *DataBase) GetUser() string {
	return d.User
}

func TestOpen(t *testing.T) {
	dbs := &DataBase{
		User:     "cosy",
		Password: "cosy",
		Host:     "127.0.0.1",
		Port:     5432,
		Name:     "cosy",
	}

	dialector := Open(dbs)

	d, ok := dialector.(*postgres.Dialector)
	if !ok {
		t.Fatal("dialector is not *Dialector")
	}
	if d.DSN == "" {
		t.Error("dialector.DSN is empty")
	}
}

type tlsDataBase struct {
	DataBase
	SSLMode string
}

func (d *tlsDataBase) GetSSLMode() string {
	return d.SSLMode
}

var trickyValues = []string{
	"two words", " lead and trail ", `it's`, `'`, `''`, `"quoted"`, `back\slash`, `ends with \`, `\'`, `\\''\`,
	"a@b", "a:b", "a/b", "/", "@", ":", "user:pass@tcp(other)/db", "a?b=c&d=e", "a=b", "50%", "%2F", "#;()[]{}",
	"x sslmode=require host=other", "x' host='other", "密码 🔑", "tab\tnew\nline",
}

func parse(t *testing.T, dbs DBSettings) *pgx.ConnConfig {
	t.Helper()

	dsn := Open(dbs).(*postgres.Dialector).DSN
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse %s: %v", dsn, err)
	}
	return cfg
}

func TestOpenKeepsEveryValue(t *testing.T) {
	for _, value := range trickyValues {
		cfg := parse(t, &DataBase{User: value, Password: value, Host: "127.0.0.1", Port: 5433, Name: value})

		if cfg.User != value || cfg.Password != value || cfg.Database != value {
			t.Errorf("%q: got user %q, password %q, database %q", value, cfg.User, cfg.Password, cfg.Database)
		}
		if cfg.Host != "127.0.0.1" || cfg.Port != 5433 || cfg.TLSConfig != nil {
			t.Errorf("%q changed the rest of the connection: host %q, port %d, tls %v",
				value, cfg.Host, cfg.Port, cfg.TLSConfig != nil)
		}
	}
}

func TestOpenEmptyPassword(t *testing.T) {
	cfg := parse(t, &DataBase{User: "cosy", Host: "127.0.0.1", Port: 5432, Name: "shop"})

	if cfg.Password != "" || cfg.Database != "shop" {
		t.Errorf("got password %q, database %q", cfg.Password, cfg.Database)
	}
}

func TestOpenSSLMode(t *testing.T) {
	database := DataBase{User: "cosy", Password: "cosy", Host: "db.example.com", Port: 5432, Name: "cosy"}

	if cfg := parse(t, &tlsDataBase{DataBase: database}); cfg.TLSConfig != nil {
		t.Error("an empty mode must keep the default, disable")
	}

	cfg := parse(t, &tlsDataBase{DataBase: database, SSLMode: "require"})
	if cfg.TLSConfig == nil || len(cfg.Fallbacks) != 0 {
		t.Error("require must not connect without TLS")
	}

	cfg = parse(t, &tlsDataBase{DataBase: database, SSLMode: "verify-full"})
	if cfg.TLSConfig == nil || cfg.TLSConfig.InsecureSkipVerify || cfg.TLSConfig.ServerName != "db.example.com" {
		t.Error("verify-full must check the certificate and the host name")
	}

	dsn := Open(&tlsDataBase{DataBase: database, SSLMode: "requird"}).(*postgres.Dialector).DSN
	if _, err := pgx.ParseConfig(dsn); err == nil {
		t.Error("an unknown mode must be an error")
	}
}
