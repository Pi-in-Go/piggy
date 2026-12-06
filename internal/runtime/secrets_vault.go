package runtime

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	vaultKeyFileName   = "vault.key"
	vaultDataFileName  = "secrets.vault"
	vaultBackendAESGCM = "aes-256-gcm"
	vaultKeySize       = 32
)

var (
	secretKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

	detectedSecretEnvVars = []string{
		"ANTHROPIC_API_KEY",
		"OPENAI_API_KEY",
		"GEMINI_API_KEY",
		"GITHUB_TOKEN",
		"DEEPSEEK_API_KEY",
		"OPENROUTER_API_KEY",
	}
)

// SecretMeta is the non-secret metadata returned by ListSecrets and SetSecret.
// It never contains plaintext secret values.
type SecretMeta struct {
	Key         string    `json:"key"`
	MaskedValue string    `json:"maskedValue"`
	UpdatedAt   time.Time `json:"updatedAt,omitempty"`
	Source      string    `json:"source"`
}

type vaultEntry struct {
	Value     string    `json:"value"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type vaultPayload struct {
	Version int                   `json:"version"`
	Secrets map[string]vaultEntry `json:"secrets"`
}

// MaskSecretValue produces a redacted representation of a secret value.
// It never returns the full plaintext secret.
func MaskSecretValue(value string) string {
	v := strings.TrimSpace(value)
	if v == "" {
		return "••••••••"
	}
	r := []rune(v)
	if len(r) <= 8 {
		return "••••••••"
	}
	prefixLen := 3
	if strings.HasPrefix(v, "sk-") {
		prefixLen = 3
	} else if len(r) < 10 {
		return "••••••••"
	}
	suffixLen := 4
	if prefixLen+suffixLen >= len(r) {
		return "••••••••"
	}
	return string(r[:prefixLen]) + "..." + string(r[len(r)-suffixLen:])
}

func validateSecretKey(key string) (string, error) {
	k := strings.TrimSpace(key)
	if k == "" || !secretKeyPattern.MatchString(k) {
		return "", fmt.Errorf("invalid secret key %q: must match [A-Za-z0-9_.-]+", key)
	}
	return k, nil
}

func (r *Runtime) vaultPaths() (keyPath, vaultPath string, err error) {
	if r == nil || strings.TrimSpace(r.dataDir) == "" {
		return "", "", errors.New("runtime data directory is unavailable")
	}
	return filepath.Join(r.dataDir, vaultKeyFileName), filepath.Join(r.dataDir, vaultDataFileName), nil
}

func loadOrCreateVaultKey(keyPath string) ([]byte, error) {
	raw, err := os.ReadFile(keyPath)
	if err == nil {
		if len(raw) != vaultKeySize {
			return nil, fmt.Errorf("invalid vault key length: got %d bytes, want %d", len(raw), vaultKeySize)
		}
		_ = os.Chmod(keyPath, 0o600)
		return raw, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read vault key: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(keyPath), 0o700); err != nil {
		return nil, fmt.Errorf("create vault directory: %w", err)
	}
	key := make([]byte, vaultKeySize)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("generate vault key: %w", err)
	}
	if err := writeFileAtomic0600(keyPath, key); err != nil {
		return nil, fmt.Errorf("write vault key: %w", err)
	}
	return key, nil
}

func loadExistingVaultKey(keyPath string) ([]byte, bool, error) {
	raw, err := os.ReadFile(keyPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("read vault key: %w", err)
	}
	if len(raw) != vaultKeySize {
		return nil, false, fmt.Errorf("invalid vault key length: got %d bytes, want %d", len(raw), vaultKeySize)
	}
	return raw, true, nil
}

func encryptAESGCM(key, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

func decryptAESGCM(key, ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("vault ciphertext is truncated")
	}
	nonce, body := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, body, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt vault: %w", err)
	}
	return plaintext, nil
}

func writeFileAtomic0600(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = os.Remove(tmpName)
	}
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		cleanup()
		return err
	}
	return os.Chmod(path, 0o600)
}

func (r *Runtime) readVaultLocked() (vaultPayload, error) {
	keyPath, vaultPath, err := r.vaultPaths()
	if err != nil {
		return vaultPayload{}, err
	}
	raw, err := os.ReadFile(vaultPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return vaultPayload{Version: 1, Secrets: map[string]vaultEntry{}}, nil
		}
		return vaultPayload{}, fmt.Errorf("read secrets vault: %w", err)
	}
	if len(raw) == 0 {
		return vaultPayload{Version: 1, Secrets: map[string]vaultEntry{}}, nil
	}
	key, exists, err := loadExistingVaultKey(keyPath)
	if err != nil {
		return vaultPayload{}, err
	}
	if !exists {
		return vaultPayload{}, errors.New("secrets vault exists without vault.key")
	}
	plain, err := decryptAESGCM(key, raw)
	if err != nil {
		return vaultPayload{}, err
	}
	var payload vaultPayload
	if err := json.Unmarshal(plain, &payload); err != nil {
		return vaultPayload{}, fmt.Errorf("decode secrets vault: %w", err)
	}
	if payload.Secrets == nil {
		payload.Secrets = map[string]vaultEntry{}
	}
	if payload.Version == 0 {
		payload.Version = 1
	}
	return payload, nil
}

func (r *Runtime) writeVaultLocked(payload vaultPayload) error {
	keyPath, vaultPath, err := r.vaultPaths()
	if err != nil {
		return err
	}
	key, err := loadOrCreateVaultKey(keyPath)
	if err != nil {
		return err
	}
	if payload.Version == 0 {
		payload.Version = 1
	}
	if payload.Secrets == nil {
		payload.Secrets = map[string]vaultEntry{}
	}
	plain, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode secrets vault: %w", err)
	}
	cipherBytes, err := encryptAESGCM(key, plain)
	if err != nil {
		return fmt.Errorf("encrypt secrets vault: %w", err)
	}
	if err := writeFileAtomic0600(vaultPath, cipherBytes); err != nil {
		return fmt.Errorf("write secrets vault: %w", err)
	}
	return nil
}

// ListSecrets returns masked metadata for stored vault secrets and detected environment variables.
// Raw plaintext secret values are never returned.
func (r *Runtime) ListSecrets() ([]SecretMeta, error) {
	r.mu.Lock()
	payload, err := r.readVaultLocked()
	r.mu.Unlock()
	if err != nil {
		return nil, err
	}

	byKey := make(map[string]SecretMeta, len(payload.Secrets)+len(detectedSecretEnvVars))
	for _, envKey := range detectedSecretEnvVars {
		if val := os.Getenv(envKey); strings.TrimSpace(val) != "" {
			byKey[envKey] = SecretMeta{
				Key:         envKey,
				MaskedValue: MaskSecretValue(val),
				Source:      "env",
			}
		}
	}
	for k, entry := range payload.Secrets {
		byKey[k] = SecretMeta{
			Key:         k,
			MaskedValue: MaskSecretValue(entry.Value),
			UpdatedAt:   entry.UpdatedAt,
			Source:      "vault",
		}
	}

	out := make([]SecretMeta, 0, len(byKey))
	for _, meta := range byKey {
		out = append(out, meta)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Key < out[j].Key
	})
	return out, nil
}

// SetSecret validates key, encrypts value with AES-256-GCM, and atomically persists secrets.vault.
func (r *Runtime) SetSecret(key, value string) (SecretMeta, error) {
	cleanKey, err := validateSecretKey(key)
	if err != nil {
		return SecretMeta{}, err
	}
	if value == "" {
		return SecretMeta{}, errors.New("secret value is required")
	}

	now := time.Now().UTC()

	r.mu.Lock()
	defer r.mu.Unlock()

	payload, err := r.readVaultLocked()
	if err != nil {
		return SecretMeta{}, err
	}
	payload.Secrets[cleanKey] = vaultEntry{
		Value:     value,
		UpdatedAt: now,
	}
	if err := r.writeVaultLocked(payload); err != nil {
		return SecretMeta{}, err
	}
	return SecretMeta{
		Key:         cleanKey,
		MaskedValue: MaskSecretValue(value),
		UpdatedAt:   now,
		Source:      "vault",
	}, nil
}

// DeleteSecret removes key from the encrypted vault.
func (r *Runtime) DeleteSecret(key string) error {
	cleanKey, err := validateSecretKey(key)
	if err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	payload, err := r.readVaultLocked()
	if err != nil {
		return err
	}
	if _, ok := payload.Secrets[cleanKey]; !ok {
		return nil
	}
	delete(payload.Secrets, cleanKey)
	return r.writeVaultLocked(payload)
}

// ResolveSecret performs an internal server-side lookup for key, checking the encrypted vault
// first and falling back to the process environment. Never expose this over HTTP.
func (r *Runtime) ResolveSecret(key string) (string, bool, error) {
	cleanKey, err := validateSecretKey(key)
	if err != nil {
		return "", false, err
	}

	r.mu.Lock()
	payload, err := r.readVaultLocked()
	r.mu.Unlock()
	if err != nil {
		return "", false, err
	}
	if entry, ok := payload.Secrets[cleanKey]; ok && entry.Value != "" {
		return entry.Value, true, nil
	}
	if envVal := os.Getenv(cleanKey); envVal != "" {
		return envVal, true, nil
	}
	return "", false, nil
}
