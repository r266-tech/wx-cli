package config

import (
	"errors"
	"testing"

	"github.com/r266-tech/wx-cli/v2/internal/keystore"
)

func TestHydrateRuntimeKeysRejectsUnsupportedSchemaAsRecordMismatch(t *testing.T) {
	cfg := &Config{
		Wxid:        "fixture",
		DBRoot:      "/fixture",
		KeyStore:    "keychain",
		KeyStoreRef: keystore.Account("/fixture", "fixture"),
	}
	err := hydrateRuntimeKeysWith(cfg, func(string, string) (*keystore.Record, error) {
		return &keystore.Record{
			SchemaVersion: 99,
			WxID:          "fixture",
			DBRoot:        "/fixture",
			Keys:          map[string]string{"salt": "key"},
		}, nil
	})
	if !errors.Is(err, ErrKeychainRecordMismatch) {
		t.Fatalf("unsupported schema error = %v, want ErrKeychainRecordMismatch", err)
	}
}
