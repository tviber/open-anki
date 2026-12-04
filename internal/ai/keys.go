package ai

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo"

	"openanki/internal/llm"
)

// Secrets is the system credential store, as mygo.Secrets implements it. A
// test passes its own to check both the store and the fallback.
type Secrets interface {
	Set(key string, value []byte) error
	Get(key string) ([]byte, error)
	Delete(key string) error
}

// Keys keeps provider API keys out of the database and out of the settings
// JSON: in the system credential store when the platform has one, and in a
// file only readable by the user when it does not.
type Keys struct {
	secrets Secrets
	path    string

	mu    sync.Mutex
	cache map[string]string
}

// NewKeys returns the key store of an app whose data lives in dir.
func NewKeys(dir string) *Keys { return NewKeysWith(mygo.Secrets, dir) }

// NewKeysWith returns a key store over a given credential store.
func NewKeysWith(secrets Secrets, dir string) *Keys {
	return &Keys{secrets: secrets, path: filepath.Join(dir, "ai-keys.json")}
}

func secretName(id string) string { return "ai-key-" + id }

// Set stores a key for a provider.
func (k *Keys) Set(id, secret string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("ai: 服务商缺少 ID")
	}
	if k.secrets != nil {
		if err := k.secrets.Set(secretName(id), []byte(secret)); err == nil {
			// A key that was in the fallback file has moved.
			k.mu.Lock()
			defer k.mu.Unlock()
			if m, err := k.load(); err == nil {
				if _, ok := m[id]; ok {
					delete(m, id)
					_ = k.write(m)
				}
			}
			return nil
		}
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	m, err := k.load()
	if err != nil {
		return err
	}
	if strings.TrimSpace(secret) == "" {
		delete(m, id)
	} else {
		m[id] = secret
	}
	return k.write(m)
}

// Get returns the key of a provider, or llm.ErrNoKey.
func (k *Keys) Get(id string) (string, error) {
	if k.secrets != nil {
		if v, err := k.secrets.Get(secretName(id)); err == nil && len(v) > 0 {
			return string(v), nil
		}
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	m, err := k.load()
	if err != nil {
		return "", err
	}
	if s := strings.TrimSpace(m[id]); s != "" {
		return s, nil
	}
	return "", llm.ErrNoKey
}

// Delete removes a provider's key from wherever it is.
func (k *Keys) Delete(id string) error {
	if k.secrets != nil {
		_ = k.secrets.Delete(secretName(id))
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	m, err := k.load()
	if err != nil {
		return err
	}
	if _, ok := m[id]; !ok {
		return nil
	}
	delete(m, id)
	return k.write(m)
}

// Hint is the last four characters of a stored key, for showing that one is
// there without showing it.
func (k *Keys) Hint(id string) string {
	key, err := k.Get(id)
	if err != nil || len(key) < 4 {
		return ""
	}
	return "…" + key[len(key)-4:]
}

// InFile reports whether any key had to be kept in the fallback file, so that
// the settings can say where the keys are.
func (k *Keys) InFile() bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	m, err := k.load()
	return err == nil && len(m) > 0
}

// load reads the fallback file once, and keeps it for the life of the app.
// The caller holds the lock.
func (k *Keys) load() (map[string]string, error) {
	if k.cache != nil {
		return k.cache, nil
	}
	m := map[string]string{}
	raw, err := os.ReadFile(k.path)
	if err == nil && len(raw) > 0 {
		_ = json.Unmarshal(raw, &m) // a damaged file starts over
	}
	if m == nil {
		m = map[string]string{}
	}
	k.cache = m
	return m, nil
}

// write saves the fallback file, readable only by the user. The caller holds
// the lock.
func (k *Keys) write(m map[string]string) error {
	if err := os.MkdirAll(filepath.Dir(k.path), 0o700); err != nil {
		return fmt.Errorf("ai: 创建密钥目录：%w", err)
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(k.path, b, 0o600); err != nil {
		return fmt.Errorf("ai: 保存密钥：%w", err)
	}
	return nil
}
