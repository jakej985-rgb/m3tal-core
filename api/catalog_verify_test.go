package api

import (
	"bytes"
	"encoding/hex"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/armor"
)

func newTestCatalogKey(t *testing.T) (*openpgp.Entity, []byte, string) {
	t.Helper()

	entity, err := openpgp.NewEntity("M3TAL test catalog", "", "test@example.com", nil)
	if err != nil {
		t.Fatalf("create test key: %v", err)
	}

	var armored bytes.Buffer
	armorWriter, err := armor.Encode(&armored, "PGP PUBLIC KEY BLOCK", nil)
	if err != nil {
		t.Fatalf("armor writer: %v", err)
	}
	if err := entity.Serialize(armorWriter); err != nil {
		t.Fatalf("serialize public key: %v", err)
	}
	if err := armorWriter.Close(); err != nil {
		t.Fatalf("close armor writer: %v", err)
	}

	return entity, armored.Bytes(), hex.EncodeToString(entity.PrimaryKey.Fingerprint[:])
}

func detachSign(t *testing.T, entity *openpgp.Entity, payload []byte) []byte {
	t.Helper()

	var signature bytes.Buffer
	if err := openpgp.ArmoredDetachSign(&signature, entity, bytes.NewReader(payload), nil); err != nil {
		t.Fatalf("sign payload: %v", err)
	}
	return signature.Bytes()
}

func useTestAnchor(t *testing.T, armoredKey []byte, fingerprint string) {
	t.Helper()

	previousKey, previousPin := pluginCatalogSigningKey, pluginCatalogSigningFingerprint
	pluginCatalogSigningKey = string(armoredKey)
	pluginCatalogSigningFingerprint = fingerprint
	t.Cleanup(func() {
		pluginCatalogSigningKey = previousKey
		pluginCatalogSigningFingerprint = previousPin
	})
}

func TestVerifyCatalogSignature(t *testing.T) {
	entity, armoredKey, fingerprint := newTestCatalogKey(t)
	catalog := []byte(`[{"name":"demo","package_name":"m3tal-plugin-demo"}]`)
	signature := detachSign(t, entity, catalog)

	t.Run("valid signature", func(t *testing.T) {
		if err := verifyCatalogSignature(catalog, signature, armoredKey, fingerprint); err != nil {
			t.Fatalf("expected valid signature, got %v", err)
		}
	})

	t.Run("lowercase fingerprint", func(t *testing.T) {
		if err := verifyCatalogSignature(catalog, signature, armoredKey, strings.ToLower(fingerprint)); err != nil {
			t.Fatalf("expected fingerprint match, got %v", err)
		}
	})

	t.Run("tampered catalog", func(t *testing.T) {
		tampered := []byte(`[{"name":"evil","package_name":"m3tal-plugin-evil"}]`)
		if err := verifyCatalogSignature(tampered, signature, armoredKey, fingerprint); err == nil {
			t.Fatal("expected tampered catalog to fail verification")
		}
	})

	t.Run("other signing key", func(t *testing.T) {
		other, _, _ := newTestCatalogKey(t)
		otherSignature := detachSign(t, other, catalog)
		if err := verifyCatalogSignature(catalog, otherSignature, armoredKey, fingerprint); err == nil {
			t.Fatal("expected a signature from another key to fail")
		}
	})

	t.Run("pinned fingerprint mismatch", func(t *testing.T) {
		err := verifyCatalogSignature(catalog, signature, armoredKey, "0000000000000000000000000000000000000000")
		if err == nil {
			t.Fatal("expected a fingerprint mismatch to fail")
		}
	})

	t.Run("malformed signature", func(t *testing.T) {
		if err := verifyCatalogSignature(catalog, []byte("not a signature"), armoredKey, fingerprint); err == nil {
			t.Fatal("expected a malformed signature to fail")
		}
	})
}

func TestEmbeddedAnchorVerifiesPublishedCatalog(t *testing.T) {
	catalog, err := os.ReadFile(filepath.Join("testdata", "catalog.json"))
	if err != nil {
		t.Fatalf("read catalog fixture: %v", err)
	}
	signature, err := os.ReadFile(filepath.Join("testdata", "catalog.json.sig"))
	if err != nil {
		t.Fatalf("read signature fixture: %v", err)
	}

	if err := verifyPluginCatalogSignature(catalog, signature); err != nil {
		t.Fatalf("published catalog does not verify against the embedded key: %v", err)
	}
}

func TestLoadVerifiedPluginCatalog(t *testing.T) {
	entity, armoredKey, fingerprint := newTestCatalogKey(t)
	useTestAnchor(t, armoredKey, fingerprint)

	path := filepath.Join(t.TempDir(), "catalog.json")
	catalog := []byte(`[{"name":"demo","package_name":"m3tal-plugin-demo"}]`)
	if err := os.WriteFile(path, catalog, 0o644); err != nil {
		t.Fatalf("write catalog: %v", err)
	}

	if _, err := loadVerifiedPluginCatalog(path); err == nil {
		t.Fatal("expected an unsigned catalog to be rejected")
	}

	if err := os.WriteFile(path+".sig", detachSign(t, entity, catalog), 0o644); err != nil {
		t.Fatalf("write signature: %v", err)
	}
	loaded, err := loadVerifiedPluginCatalog(path)
	if err != nil {
		t.Fatalf("expected a signed catalog to load, got %v", err)
	}
	if !bytes.Equal(loaded, catalog) {
		t.Fatal("loaded catalog bytes differ from the signed file")
	}

	if err := os.WriteFile(path, []byte(`[{"name":"evil"}]`), 0o644); err != nil {
		t.Fatalf("rewrite catalog: %v", err)
	}
	if _, err := loadVerifiedPluginCatalog(path); err == nil {
		t.Fatal("expected a tampered catalog to be rejected")
	}
}

func TestLoadPluginCatalogEntriesLogsRejectionOnce(t *testing.T) {
	_, armoredKey, fingerprint := newTestCatalogKey(t)
	useTestAnchor(t, armoredKey, fingerprint)

	path := filepath.Join(t.TempDir(), "catalog.json")
	if err := os.WriteFile(path, []byte(`[{"name":"unsigned"}]`), 0o644); err != nil {
		t.Fatalf("write unsigned catalog: %v", err)
	}

	previousPaths := pluginCatalogPaths
	pluginCatalogPaths = func() []string { return []string{path} }
	t.Cleanup(func() { pluginCatalogPaths = previousPaths })

	previousTracker := rejectedCatalogs
	rejectedCatalogs = &catalogRejections{seen: map[string]struct{}{}}
	t.Cleanup(func() { rejectedCatalogs = previousTracker })

	var output bytes.Buffer
	previousWriter, previousFlags := log.Writer(), log.Flags()
	log.SetOutput(&output)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(previousWriter)
		log.SetFlags(previousFlags)
	})

	for i := 0; i < 3; i++ {
		if _, ok := loadPluginCatalogEntries(); ok {
			t.Fatal("expected the unsigned catalog to be skipped")
		}
	}
	if got := strings.Count(output.String(), "Ignoring plugin catalog"); got != 1 {
		t.Fatalf("expected one log line for three rebuilds, got %d: %s", got, output.String())
	}
}

func TestLoadPluginCatalogEntriesSkipsUnsignedFile(t *testing.T) {
	entity, armoredKey, fingerprint := newTestCatalogKey(t)
	useTestAnchor(t, armoredKey, fingerprint)

	dir := t.TempDir()
	unsignedPath := filepath.Join(dir, "catalog.json")
	if err := os.WriteFile(unsignedPath, []byte(`[{"name":"unsigned"}]`), 0o644); err != nil {
		t.Fatalf("write unsigned catalog: %v", err)
	}

	signedPath := filepath.Join(dir, "signed.json")
	signedCatalog := []byte(`[{"name":"demo","package_name":"m3tal-plugin-demo"}]`)
	if err := os.WriteFile(signedPath, signedCatalog, 0o644); err != nil {
		t.Fatalf("write signed catalog: %v", err)
	}
	if err := os.WriteFile(signedPath+".sig", detachSign(t, entity, signedCatalog), 0o644); err != nil {
		t.Fatalf("write signature: %v", err)
	}

	previousPaths := pluginCatalogPaths
	pluginCatalogPaths = func() []string { return []string{unsignedPath, signedPath} }
	t.Cleanup(func() { pluginCatalogPaths = previousPaths })

	entries, ok := loadPluginCatalogEntries()
	if !ok {
		t.Fatal("expected the signed catalog to be used")
	}
	if len(entries) != 1 || entries[0].Name != "demo" {
		t.Fatalf("expected the signed catalog entry, got %+v", entries)
	}
}
