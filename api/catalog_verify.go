package api

import (
	"bytes"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/ProtonMail/go-crypto/openpgp"
)

// pluginCatalogSigningFingerprint pins the primary key that signs the
// published plugin catalog. The one-off catalog signing workflow uses the same
// fingerprint as its default. Change both in the same commit when the key
// rotates. It is a variable so tests can substitute a generated key.
var pluginCatalogSigningFingerprint = "B95A45C647577DEBCC877C49AF6190B0C01346DD"

// pluginCatalogSigningKey is the public half of the catalog signing key. It is
// a trust anchor, not a secret, and it lets Core verify a catalog without
// network access or a local GPG keyring.
//
//go:embed plugin-catalog-signing-key.asc
var pluginCatalogSigningKey string

// pluginCatalogPaths lists the catalog files Core reads, in priority order.
// It is a variable so tests can point it at a temporary directory.
var pluginCatalogPaths = func() []string {
	home, _ := os.UserHomeDir()
	return []string{
		"/home/m3tal/apps/m3tal-plugins/catalog.json",
		filepath.Join(home, "apps", "m3tal-plugins", "catalog.json"),
		"/etc/m3tal/catalog.json",
		"/usr/share/m3tal/catalog.json",
	}
}

// verifyPluginCatalogSignature checks the detached signature of a catalog file
// against the embedded trust anchor.
func verifyPluginCatalogSignature(catalog, signature []byte) error {
	return verifyCatalogSignature(catalog, signature, []byte(pluginCatalogSigningKey), pluginCatalogSigningFingerprint)
}

// verifyCatalogSignature checks a detached OpenPGP signature and requires the
// signing key to match the pinned fingerprint.
func verifyCatalogSignature(catalog, signature, armoredKey []byte, pinnedFingerprint string) error {
	pinned := normalizeFingerprint(pinnedFingerprint)
	if pinned == "" {
		return errors.New("plugin catalog signing fingerprint is empty")
	}

	keyring, err := openpgp.ReadArmoredKeyRing(bytes.NewReader(armoredKey))
	if err != nil {
		return fmt.Errorf("read plugin catalog signing key: %w", err)
	}

	signer, err := openpgp.CheckArmoredDetachedSignature(keyring, bytes.NewReader(catalog), bytes.NewReader(signature), nil)
	if err != nil {
		return fmt.Errorf("plugin catalog signature is not valid: %w", err)
	}

	primary := normalizeFingerprint(hex.EncodeToString(signer.PrimaryKey.Fingerprint))
	if primary != pinned {
		return fmt.Errorf("plugin catalog is signed by %s, expected %s", primary, pinned)
	}
	return nil
}

func normalizeFingerprint(value string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(value), " ", ""))
}

// loadVerifiedPluginCatalog reads a catalog file and its detached signature.
// A catalog without a valid signature is rejected, so a tampered or unsigned
// file can never replace the built-in catalog.
func loadVerifiedPluginCatalog(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, errors.New("catalog file is empty")
	}
	signature, err := os.ReadFile(path + ".sig")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("catalog signature %s.sig is missing", path)
		}
		return nil, fmt.Errorf("read catalog signature: %w", err)
	}
	if err := verifyPluginCatalogSignature(data, signature); err != nil {
		return nil, err
	}
	return data, nil
}

// catalogRejections remembers rejected catalog paths. A rebuild runs on every
// catalog request, so the same warning must not repeat for each rebuild.
type catalogRejections struct {
	mu   sync.Mutex
	seen map[string]struct{}
}

func (r *catalogRejections) logOnce(path string, err error) {
	r.mu.Lock()
	if _, logged := r.seen[path]; logged {
		r.mu.Unlock()
		return
	}
	r.seen[path] = struct{}{}
	r.mu.Unlock()

	log.Printf("⚠️  Ignoring plugin catalog %s: %v", path, err)
}

var rejectedCatalogs = &catalogRejections{seen: map[string]struct{}{}}

// loadPluginCatalogEntries returns the entries of the first catalog file that
// has a valid signature. Unsigned or invalid files are logged once and skipped.
func loadPluginCatalogEntries() ([]CatalogPluginDTO, bool) {
	for _, path := range pluginCatalogPaths() {
		data, err := loadVerifiedPluginCatalog(path)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				rejectedCatalogs.logOnce(path, err)
			}
			continue
		}
		var entries []CatalogPluginDTO
		if err := json.Unmarshal(data, &entries); err != nil {
			rejectedCatalogs.logOnce(path, err)
			continue
		}
		if len(entries) == 0 {
			rejectedCatalogs.logOnce(path, errors.New("catalog has no entries"))
			continue
		}
		return entries, true
	}
	return nil, false
}
