package ai

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestProviderPresetsHaveStableIDs(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range ProviderPresets() {
		if p.ID == "" || seen[p.ID] {
			t.Fatalf("预置 ID 为空或重复: %+v", p)
		}
		seen[p.ID] = true
		if p.Custom {
			continue
		}
		if p.Name == "" || p.BaseURL == "" {
			t.Fatalf("预置缺少名称或地址: %+v", p)
		}
		if InferProviderID(p.BaseURL) != p.ID {
			t.Fatalf("地址无法反推预置 ID: %s -> %s", p.BaseURL, InferProviderID(p.BaseURL))
		}
	}
}

func TestNormalizeBaseURL(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{" https://api.example.com/v1/ ", "https://api.example.com/v1"},
		{"https://api.example.com/v1/chat/completions/", "https://api.example.com/v1"},
		{"", ""},
	}
	for _, c := range cases {
		if got := NormalizeBaseURL(c.raw); got != c.want {
			t.Fatalf("NormalizeBaseURL(%q)=%q, want %q", c.raw, got, c.want)
		}
	}
}

func TestNewSettingsStoreUsesEnvFallback(t *testing.T) {
	t.Setenv("MINGYUN_MODEL_SETTINGS", "on")
	cfg := Config{
		BaseURL:     "https://api.deepseek.com/v1/",
		APIKey:      "sk-12345678",
		Model:       "deepseek-chat",
		Timeout:     45 * time.Second,
		MaxTokens:   1800,
		Temperature: 0.3,
	}
	store, err := NewSettingsStore(filepath.Join(t.TempDir(), "ai.json"), cfg)
	if err != nil {
		t.Fatal(err)
	}
	view := store.View()
	if !view.Enabled || view.Source != "env" {
		t.Fatalf("view = %+v", view)
	}
	if view.ProviderID != "deepseek" || view.ProviderName != "深度求索 DeepSeek" {
		t.Fatalf("provider = %+v", view)
	}
	if !view.HasKey || view.KeyHint != "••••5678" {
		t.Fatalf("key hint = %q", view.KeyHint)
	}
	if len(view.Presets) < 8 {
		t.Fatalf("presets 太少: %d", len(view.Presets))
	}
	if got := store.Config(); got.APIKey != "sk-12345678" || got.Model != "deepseek-chat" {
		t.Fatalf("config = %+v", got)
	}
}

func TestSettingsStoreSaveReloadAndClear(t *testing.T) {
	t.Setenv("MINGYUN_MODEL_SETTINGS", "on")
	path := filepath.Join(t.TempDir(), "nested", "ai-settings.json")
	store, err := NewSettingsStore(path, Config{})
	if err != nil {
		t.Fatal(err)
	}
	err = store.Update(Settings{
		ProviderID:  "deepseek",
		BaseURL:     "https://api.deepseek.com/v1/",
		APIKey:      "sk-abcdefgh",
		Model:       "deepseek-chat",
		Temperature: 0.35,
		MaxTokens:   2000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("配置文件未落盘: %v", err)
	}

	reloaded, err := NewSettingsStore(path, Config{})
	if err != nil {
		t.Fatal(err)
	}
	view := reloaded.View()
	if !view.Enabled || view.Source != "file" || view.Model != "deepseek-chat" {
		t.Fatalf("reload view = %+v", view)
	}
	if !view.HasKey || view.KeyHint != "••••efgh" {
		t.Fatalf("reload key = %+v", view)
	}
	if got := reloaded.Config().APIKey; got != "sk-abcdefgh" {
		t.Fatalf("reload key = %q", got)
	}

	if err := reloaded.Clear(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("Clear 后文件仍存在: %v", err)
	}
	after := reloaded.View()
	if after.Enabled || after.Source != "none" {
		t.Fatalf("Clear 后 view = %+v", after)
	}
}

func TestSettingsStoreEncryptsAPIKeyAtRest(t *testing.T) {
	t.Setenv("MINGYUN_MODEL_SETTINGS", "on")
	path := filepath.Join(t.TempDir(), "ai-settings.json")
	apiKey := "sk-very-secret-123456"
	store, err := NewSettingsStore(path, Config{})
	if err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(filepath.Dir(path), settingsKeyFileName)
	keyData, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(keyData) != settingsKeySize {
		t.Fatalf("本地密钥长度 = %d, want %d", len(keyData), settingsKeySize)
	}
	if err := store.Update(Settings{
		ProviderID:  "deepseek",
		BaseURL:     "https://api.deepseek.com/v1",
		APIKey:      apiKey,
		Model:       "deepseek-chat",
		Temperature: 0.3,
		MaxTokens:   1200,
	}); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), apiKey) {
		t.Fatal("ai-settings.json 不应包含明文 API Key")
	}
	var file settingsFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if file.Version != settingsFileVersion {
		t.Fatalf("配置文件版本 = %d, want %d", file.Version, settingsFileVersion)
	}
	if file.APIKeyCipher == "" || file.Settings.APIKey != "" {
		t.Fatalf("加密字段不符合预期: %+v", file)
	}

	reloaded, err := NewSettingsStore(path, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.Config().APIKey; got != apiKey {
		t.Fatalf("重载 Key = %q", got)
	}
	if !reloaded.View().KeyEncrypted {
		t.Fatal("重载后应标记 Key 已加密")
	}
}

func TestSettingsStoreAppSecretEncryption(t *testing.T) {
	t.Setenv("MINGYUN_MODEL_SETTINGS", "on")
	path := filepath.Join(t.TempDir(), "ai-settings.json")
	secret := []byte("0123456789abcdef")
	apiKey := "sk-app-secret-abcdef"
	store, err := NewSettingsStoreWithSecret(path, Config{}, secret)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(path), settingsKeyFileName)); !os.IsNotExist(err) {
		t.Fatal("APP_SECRET 模式不应生成本地密钥文件")
	}
	if err := store.Update(Settings{
		ProviderID: "deepseek",
		BaseURL:    "https://api.deepseek.com/v1",
		APIKey:     apiKey,
		Model:      "deepseek-chat",
	}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), apiKey) {
		t.Fatal("APP_SECRET 模式下配置文件不应包含明文 Key")
	}
	reloaded, err := NewSettingsStoreWithSecret(path, Config{}, secret)
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.Config().APIKey; got != apiKey {
		t.Fatalf("同 APP_SECRET 重载 Key = %q", got)
	}
	if _, err := NewSettingsStoreWithSecret(path, Config{}, []byte("fedcba9876543210")); err == nil {
		t.Fatal("不同 APP_SECRET 不应解密成功")
	}
}

func TestSettingsStoreMigratesLegacyPlaintext(t *testing.T) {
	t.Setenv("MINGYUN_MODEL_SETTINGS", "on")
	path := filepath.Join(t.TempDir(), "ai-settings.json")
	legacyKey := "sk-legacy-plaintext"
	legacy := settingsFile{
		Version: 1,
		Settings: Settings{
			ProviderID: "deepseek",
			BaseURL:    "https://api.deepseek.com/v1",
			APIKey:     legacyKey,
			Model:      "deepseek-chat",
			MaxTokens:  1200,
		},
	}
	raw, err := json.MarshalIndent(legacy, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	store, err := NewSettingsStore(path, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if got := store.Config().APIKey; got != legacyKey {
		t.Fatalf("迁移后内存 Key = %q", got)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), legacyKey) {
		t.Fatal("迁移后文件不应保留明文 Key")
	}
	var migrated settingsFile
	if err := json.Unmarshal(data, &migrated); err != nil {
		t.Fatal(err)
	}
	if migrated.Version != settingsFileVersion || migrated.APIKeyCipher == "" {
		t.Fatalf("迁移格式 = %+v", migrated)
	}
	reloaded, err := NewSettingsStore(path, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.Config().APIKey; got != legacyKey {
		t.Fatalf("迁移后重载 Key = %q", got)
	}
}

func TestSettingsStoreRejectsPlaintextV2(t *testing.T) {
	t.Setenv("MINGYUN_MODEL_SETTINGS", "on")
	path := filepath.Join(t.TempDir(), "ai-settings.json")
	raw := []byte(`{
  "version": 2,
  "settings": {
    "provider_id": "deepseek",
    "base_url": "https://api.deepseek.com/v1",
    "api_key": "sk-plain-v2-must-not-load",
    "model": "deepseek-chat"
  }
}`)
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewSettingsStore(path, Config{}); err == nil || !strings.Contains(err.Error(), "仍含明文") {
		t.Fatalf("version 2 明文配置应拒绝载入，err=%v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(after), "sk-plain-v2-must-not-load") {
		t.Fatal("拒绝载入时不应改写原文件")
	}
}

func TestSettingsStoreDegradedIsReadOnly(t *testing.T) {
	t.Setenv("MINGYUN_MODEL_SETTINGS", "on")
	reason := "解密模型 Key 失败（APP_SECRET 或本地密钥不匹配）"
	store := NewDegradedSettings(Config{BaseURL: "https://api.deepseek.com/v1", Model: "deepseek-chat"}, reason)
	if store.Writable() {
		t.Fatal("故障降级的存储应为只读")
	}
	view := store.View()
	if view.Source != "env" || view.ReadOnlyReason != reason {
		t.Fatalf("降级视图 = %+v", view)
	}
	err := store.Update(Settings{ProviderID: "deepseek", BaseURL: "https://api.deepseek.com/v1", APIKey: "sk-x", Model: "deepseek-chat"})
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Fatalf("降级存储不应接受保存，err=%v", err)
	}
	if err := store.Clear(); err == nil {
		t.Fatal("降级存储不应接受撤去")
	}
}

func TestSettingsStorePlaceholderSecretUsesLocalKey(t *testing.T) {
	t.Setenv("MINGYUN_MODEL_SETTINGS", "on")
	dir := t.TempDir()
	path := filepath.Join(dir, "ai-settings.json")
	apiKey := "sk-placeholder-falls-back-to-local-key"
	store, err := NewSettingsStoreWithSecret(path, Config{}, []byte(insecureSettingsSecret))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, settingsKeyFileName)); err != nil {
		t.Fatalf("占位 APP_SECRET 应回退到本地密钥文件: %v", err)
	}
	if err := store.Update(Settings{ProviderID: "deepseek", BaseURL: "https://api.deepseek.com/v1", APIKey: apiKey, Model: "deepseek-chat"}); err != nil {
		t.Fatal(err)
	}
	reloaded, err := NewSettingsStoreWithSecret(path, Config{}, []byte(insecureSettingsSecret))
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.Config().APIKey; got != apiKey {
		t.Fatalf("占位 APP_SECRET 重载 Key = %q", got)
	}
}

func TestSettingsStoreValidatesAddress(t *testing.T) {
	t.Setenv("MINGYUN_MODEL_SETTINGS", "on")
	store, err := NewSettingsStore("", Config{})
	if err != nil {
		t.Fatal(err)
	}
	tests := []Settings{
		{BaseURL: "https://api.example.com/v1", APIKey: "k"},
		{BaseURL: "ftp://api.example.com/v1", Model: "m", APIKey: "k"},
		{BaseURL: "https://api.example.com/v1", Model: "m", APIKey: "k", Temperature: 3},
	}
	for _, in := range tests {
		if err := store.Update(in); err != nil {
			continue
		}
		t.Fatalf("应拒绝非法配置: %+v", in)
	}
}

func TestIsLocalBaseURL(t *testing.T) {
	for _, base := range []string{"http://localhost:11434/v1", "http://127.0.0.1:8000/v1", "http://host.docker.internal:11434/v1"} {
		if !IsLocalBaseURL(base) {
			t.Errorf("%s 应识别为本机端点", base)
		}
	}
	if IsLocalBaseURL("https://api.deepseek.com/v1") {
		t.Fatal("公网地址不应识别为本机")
	}
}

func TestSettingsStoreFallbackRoundTrip(t *testing.T) {
	t.Setenv("MINGYUN_MODEL_SETTINGS", "on")
	t.Setenv("MINGYUN_AI_FALLBACK_BASE_URL", "")
	t.Setenv("MINGYUN_AI_FALLBACK_API_KEY", "")
	t.Setenv("MINGYUN_AI_FALLBACK_MODEL", "")
	path := filepath.Join(t.TempDir(), "ai-settings.json")
	store, err := NewSettingsStore(path, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if store.View().Fallback.Enabled {
		t.Fatal("没有配置时备用线路不应启用")
	}
	if err := store.Update(Settings{ProviderID: "deepseek", BaseURL: "https://api.deepseek.com/v1", APIKey: "sk-primary", Model: "deepseek-chat"}); err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateFallback(Settings{ProviderID: "moonshot", BaseURL: "https://api.moonshot.cn/v1", APIKey: "sk-fallback-9999", Model: "kimi-k2"}); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "sk-fallback-9999") || strings.Contains(string(raw), "sk-primary") {
		t.Fatal("文件不应含明文 Key")
	}
	var file settingsFile
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	if file.Fallback == nil || file.FallbackAPIKeyCipher == "" || file.APIKeyCipher == "" {
		t.Fatalf("文件应同时含主线路与备用线路密文: %s", raw)
	}
	if file.Fallback.Model != "kimi-k2" || file.Fallback.APIKey != "" {
		t.Fatalf("备用线路块 = %+v", file.Fallback)
	}
	// Windows 的 ACL 映射不到 POSIX 权限位，Go 的 chmod 只影响只读位，
	// 权限断言只在类 Unix 平台执行。
	if runtime.GOOS != "windows" {
		if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
			t.Fatalf("文件权限应为 0600（err=%v）", err)
		}
	}

	view := store.View()
	if !view.Fallback.Enabled || view.Fallback.Model != "kimi-k2" || view.Fallback.Source != "file" {
		t.Fatalf("备用线路视图 = %+v", view.Fallback)
	}
	if !view.Fallback.HasKey || view.Fallback.KeyHint != "••••9999" || !view.Fallback.KeyEncrypted {
		t.Fatalf("备用线路 Key 视图 = %+v", view.Fallback)
	}
	if view.Fallback.ProviderID != "moonshot" || view.Fallback.ProviderName != "Kimi" {
		t.Fatalf("备用线路服务商 = %+v", view.Fallback)
	}
	if fb := store.FallbackConfig(); fb.APIKey != "sk-fallback-9999" || fb.Model != "kimi-k2" || fb.Timeout != store.Config().Timeout {
		t.Fatalf("FallbackConfig = %+v", fb)
	}

	reloaded, err := NewSettingsStore(path, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if fb := reloaded.FallbackConfig(); fb.APIKey != "sk-fallback-9999" || fb.Model != "kimi-k2" {
		t.Fatalf("重载后备用线路 = %+v", fb)
	}
	if cfg := reloaded.Config(); cfg.APIKey != "sk-primary" || cfg.Model != "deepseek-chat" {
		t.Fatalf("重载后主线路 = %+v", cfg)
	}
}

func TestSettingsStoreFallbackOnlyKeepsEnvPrimary(t *testing.T) {
	t.Setenv("MINGYUN_MODEL_SETTINGS", "on")
	t.Setenv("MINGYUN_AI_FALLBACK_BASE_URL", "")
	t.Setenv("MINGYUN_AI_FALLBACK_API_KEY", "")
	t.Setenv("MINGYUN_AI_FALLBACK_MODEL", "")
	path := filepath.Join(t.TempDir(), "ai-settings.json")
	envPrimary := Config{BaseURL: "https://api.deepseek.com/v1", APIKey: "sk-env", Model: "env-model"}
	store, err := NewSettingsStore(path, envPrimary)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateFallback(Settings{ProviderID: "moonshot", BaseURL: "https://api.moonshot.cn/v1", APIKey: "sk-fallback", Model: "kimi-k2"}); err != nil {
		t.Fatal(err)
	}
	reloaded, err := NewSettingsStore(path, envPrimary)
	if err != nil {
		t.Fatal(err)
	}
	view := reloaded.View()
	if view.Source != "env" || view.Model != "env-model" || !view.Enabled {
		t.Fatalf("只保存备用线路时主线路应继续走环境变量，实际 %+v", view)
	}
	if !view.Fallback.Enabled || view.Fallback.Source != "file" || view.Fallback.Model != "kimi-k2" {
		t.Fatalf("备用线路应从文件载入，实际 %+v", view.Fallback)
	}
	if fb := reloaded.FallbackConfig(); fb.APIKey != "sk-fallback" {
		t.Fatalf("备用线路 Key = %q", fb.APIKey)
	}
}

func TestSettingsStoreClearFallback(t *testing.T) {
	t.Setenv("MINGYUN_MODEL_SETTINGS", "on")
	t.Setenv("MINGYUN_AI_FALLBACK_BASE_URL", "")
	t.Setenv("MINGYUN_AI_FALLBACK_API_KEY", "")
	t.Setenv("MINGYUN_AI_FALLBACK_MODEL", "")

	t.Run("文件里只剩备用线路时连文件删掉", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "ai-settings.json")
		store, err := NewSettingsStore(path, Config{})
		if err != nil {
			t.Fatal(err)
		}
		if err := store.UpdateFallback(Settings{BaseURL: "https://api.moonshot.cn/v1", APIKey: "k", Model: "kimi-k2"}); err != nil {
			t.Fatal(err)
		}
		if err := store.ClearFallback(); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("文件应已删除: %v", err)
		}
		if store.View().Fallback.Enabled {
			t.Fatal("撤去后备用线路不应启用")
		}
	})

	t.Run("主线路保留，备用线路回到环境变量", func(t *testing.T) {
		t.Setenv("MINGYUN_AI_FALLBACK_BASE_URL", "https://api.moonshot.cn/v1")
		t.Setenv("MINGYUN_AI_FALLBACK_API_KEY", "sk-env-fallback")
		t.Setenv("MINGYUN_AI_FALLBACK_MODEL", "env-fallback-model")
		path := filepath.Join(t.TempDir(), "ai-settings.json")
		store, err := NewSettingsStore(path, Config{})
		if err != nil {
			t.Fatal(err)
		}
		if err := store.Update(Settings{ProviderID: "deepseek", BaseURL: "https://api.deepseek.com/v1", APIKey: "sk-primary", Model: "deepseek-chat"}); err != nil {
			t.Fatal(err)
		}
		if err := store.UpdateFallback(Settings{ProviderID: "moonshot", BaseURL: "https://api.moonshot.cn/v1", APIKey: "sk-file-fallback", Model: "kimi-k2"}); err != nil {
			t.Fatal(err)
		}
		if err := store.ClearFallback(); err != nil {
			t.Fatal(err)
		}
		view := store.View()
		if view.Source != "file" || view.Model != "deepseek-chat" {
			t.Fatalf("主线路不应受影响: %+v", view)
		}
		if !view.Fallback.Enabled || view.Fallback.Source != "env" || view.Fallback.Model != "env-fallback-model" {
			t.Fatalf("备用线路应回到环境变量: %+v", view.Fallback)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "fallback") {
			t.Fatalf("文件不应再含备用线路块: %s", raw)
		}
		reloaded, err := NewSettingsStore(path, Config{})
		if err != nil {
			t.Fatal(err)
		}
		if reloaded.View().Fallback.Source != "env" || reloaded.Config().APIKey != "sk-primary" {
			t.Fatalf("重载后 = %+v / %+v", reloaded.View().Fallback, reloaded.Config())
		}
	})
}

func TestSettingsStoreClearRemovesFallbackTogether(t *testing.T) {
	t.Setenv("MINGYUN_MODEL_SETTINGS", "on")
	t.Setenv("MINGYUN_AI_FALLBACK_BASE_URL", "")
	t.Setenv("MINGYUN_AI_FALLBACK_API_KEY", "")
	t.Setenv("MINGYUN_AI_FALLBACK_MODEL", "")
	store, err := NewSettingsStore(filepath.Join(t.TempDir(), "ai-settings.json"), Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Update(Settings{BaseURL: "https://api.deepseek.com/v1", APIKey: "k", Model: "deepseek-chat"}); err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateFallback(Settings{BaseURL: "https://api.moonshot.cn/v1", APIKey: "k", Model: "kimi-k2"}); err != nil {
		t.Fatal(err)
	}
	if err := store.Clear(); err != nil {
		t.Fatal(err)
	}
	if store.View().Fallback.Enabled || store.FallbackConfig().Enabled() {
		t.Fatal("撤去网页配置应连同备用线路一起撤去")
	}
}

func TestSettingsStoreFallbackValidation(t *testing.T) {
	t.Setenv("MINGYUN_MODEL_SETTINGS", "on")
	t.Setenv("MINGYUN_AI_FALLBACK_BASE_URL", "")
	t.Setenv("MINGYUN_AI_FALLBACK_API_KEY", "")
	t.Setenv("MINGYUN_AI_FALLBACK_MODEL", "")
	store, err := NewSettingsStore("", Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Update(Settings{ProviderID: "deepseek", BaseURL: "https://api.deepseek.com/v1", APIKey: "k", Model: "deepseek-chat"}); err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateFallback(Settings{BaseURL: "https://api.deepseek.com/v1", APIKey: "k", Model: "deepseek-chat"}); err == nil || !strings.Contains(err.Error(), "不能与主线路相同") {
		t.Fatalf("与主线路相同的备用线路应被拒绝，err=%v", err)
	}
	if err := store.UpdateFallback(Settings{BaseURL: "https://api.deepseek.com/v1", APIKey: "k", Model: "deepseek-reasoner"}); err != nil {
		t.Fatalf("同一服务商的不同模型应允许: %v", err)
	}
	if err := store.UpdateFallback(Settings{BaseURL: "", APIKey: "k"}); err == nil {
		t.Fatal("备用线路必须完整")
	}
	if err := store.UpdateFallback(Settings{BaseURL: "https://api.moonshot.cn/v1", Model: "kimi-k2"}); err == nil {
		t.Fatal("远端备用线路也必须带 Key")
	}
	if err := store.UpdateFallback(Settings{BaseURL: "https://api.moonshot.cn/v1", APIKey: "k", Model: "kimi-k2", Temperature: 3}); err == nil {
		t.Fatal("temperature 越界应被拒绝")
	}
}

func TestSettingsStoreFallbackDegradedReadOnly(t *testing.T) {
	reason := "解密模型 Key 失败"
	store := NewDegradedSettings(Config{}, reason)
	err := store.UpdateFallback(Settings{BaseURL: "https://api.moonshot.cn/v1", APIKey: "k", Model: "kimi-k2"})
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Fatalf("降级只读时不应接受备用线路保存，err=%v", err)
	}
	if err := store.ClearFallback(); err == nil {
		t.Fatal("降级只读时不应撤去备用线路")
	}
}

func TestSettingsStoreEnvFallback(t *testing.T) {
	t.Setenv("MINGYUN_MODEL_SETTINGS", "on")
	t.Setenv("MINGYUN_AI_FALLBACK_BASE_URL", "https://api.moonshot.cn/v1")
	t.Setenv("MINGYUN_AI_FALLBACK_API_KEY", "sk-env-fallback")
	t.Setenv("MINGYUN_AI_FALLBACK_MODEL", "kimi-env")
	store, err := NewSettingsStore(filepath.Join(t.TempDir(), "ai-settings.json"), Config{})
	if err != nil {
		t.Fatal(err)
	}
	fb := store.View().Fallback
	if !fb.Enabled || fb.Source != "env" || fb.Model != "kimi-env" || fb.KeyEncrypted || !fb.HasKey {
		t.Fatalf("环境变量备用线路视图 = %+v", fb)
	}
	if fb.KeyHint != "••••back" {
		t.Fatalf("环境变量备用线路 Key 尾号 = %q", fb.KeyHint)
	}
	if cfg := store.FallbackConfig(); cfg.APIKey != "sk-env-fallback" || cfg.Model != "kimi-env" {
		t.Fatalf("FallbackConfig = %+v", cfg)
	}
}

func TestSettingsStoreRejectsFallbackPlaintextKey(t *testing.T) {
	t.Setenv("MINGYUN_MODEL_SETTINGS", "on")
	path := filepath.Join(t.TempDir(), "ai-settings.json")
	store, err := NewSettingsStore(path, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateFallback(Settings{BaseURL: "https://api.moonshot.cn/v1", APIKey: "k", Model: "kimi-k2"}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file settingsFile
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	file.Fallback.APIKey = "plaintext-leak"
	tampered, _ := json.Marshal(file)
	if err := os.WriteFile(path, tampered, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewSettingsStore(path, Config{}); err == nil || !strings.Contains(err.Error(), "备用线路仍含明文") {
		t.Fatalf("含明文 Key 的备用线路应拒绝载入，err=%v", err)
	}
}
