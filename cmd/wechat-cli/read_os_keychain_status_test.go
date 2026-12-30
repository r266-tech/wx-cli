package main

import (
	"errors"
	"testing"

	"github.com/r266-tech/wx-cli/v2/internal/config"
	"github.com/r266-tech/wx-cli/v2/internal/keystore"
)

func TestReadOSStatusKeepsKeychainStoreForInvalidRecord(t *testing.T) {
	old := loadPersistentOrRuntimeConfig
	t.Cleanup(func() { loadPersistentOrRuntimeConfig = old })

	loadPersistentOrRuntimeConfig = func() (*config.Config, error) {
		return nil, config.ErrKeychainRecordMismatch
	}

	status := (&server{}).readOSStatus(false)
	if status["key_store"] != "keychain" {
		t.Fatalf("key_store = %#v, want keychain", status["key_store"])
	}
	if status["blocked_by"] != "keychain_record_invalid" {
		t.Fatalf("blocked_by = %#v, want keychain_record_invalid", status["blocked_by"])
	}
	if status["readiness"] != "blocked" {
		t.Fatalf("readiness = %#v, want blocked", status["readiness"])
	}
	if status["config_error"] != config.ErrKeychainRecordMismatch.Error() {
		t.Fatalf("config_error = %#v", status["config_error"])
	}
}

func TestReadOSStatusStillReportsMalformedConfigAsConfigError(t *testing.T) {
	old := loadPersistentOrRuntimeConfig
	t.Cleanup(func() { loadPersistentOrRuntimeConfig = old })

	loadPersistentOrRuntimeConfig = func() (*config.Config, error) {
		return nil, errors.New("config.json: unexpected end of JSON input")
	}

	status := (&server{}).readOSStatus(false)
	if status["key_store"] != "missing" {
		t.Fatalf("key_store = %#v, want missing", status["key_store"])
	}
	if status["blocked_by"] != "config_error" {
		t.Fatalf("blocked_by = %#v, want config_error", status["blocked_by"])
	}
}

func TestKeychainLoadErrorRecognisesInvalidRecord(t *testing.T) {
	if !isKeychainLoadError(config.ErrKeychainRecordMismatch) {
		t.Fatal("schema-mismatched Keychain record not recognised")
	}
	if !isKeychainLoadError(config.ErrKeychainReferenceMismatch) {
		t.Fatal("Keychain reference mismatch not recognised")
	}
	if !isKeychainLoadError(config.ErrKeychainEpochRollback) {
		t.Fatal("Keychain epoch rollback not recognised")
	}
	if !isKeychainLoadError(config.ErrKeychainRuntimeUnavailable) {
		t.Fatal("redacted Keychain failure not recognised")
	}
	if !isKeychainLoadError(errors.Join(config.ErrKeychainRuntimeUnavailable, keystore.ErrItemNotFound)) {
		t.Fatal("joined Keychain failure not recognised")
	}
	if isKeychainLoadError(errors.New("config.json: unexpected end of JSON input")) {
		t.Fatal("config parse error must not be reported as a Keychain problem")
	}
}
