package ai

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Settings 一份可持久化的模型接入配置。
//
// APIKey 只保存在服务端配置文件里，SettingsView 只返回掩码，不把 Key 回传浏览器。
type Settings struct {
	ProviderID  string    `json:"provider_id"`
	BaseURL     string    `json:"base_url"`
	APIKey      string    `json:"api_key"`
	Model       string    `json:"model"`
	Temperature float64   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type settingsFile struct {
	Version      int      `json:"version"`
	Settings     Settings `json:"settings"`
	APIKeyCipher string   `json:"api_key_cipher,omitempty"`
	// Fallback 备用线路：主线路 429 / 超时 / 5xx 时自动切过去。只有网页保存过才有。
	Fallback *Settings `json:"fallback,omitempty"`
	// FallbackAPIKeyCipher 备用线路 Key 的 AES-GCM 密文，与主线路共用一把加密密钥。
	FallbackAPIKeyCipher string `json:"fallback_api_key_cipher,omitempty"`
}

const (
	settingsFileVersion    = 2
	settingsKeySize        = 32
	settingsKeyFileName    = "ai-settings.key"
	settingsKeyContext     = "mingyun/ai-settings/v1"
	settingsAAD            = "mingyun-ai-settings-v1"
	insecureSettingsSecret = "change-me-in-production-please"
)

// AISettingsView 是设置接口与前端共用的只读快照，不含明文 Key。
type AISettingsView struct {
	Enabled        bool    `json:"enabled"`
	ProviderID     string  `json:"provider_id"`
	ProviderName   string  `json:"provider_name"`
	Provider       string  `json:"provider"`
	Model          string  `json:"model"`
	BaseURL        string  `json:"base_url"`
	HasKey         bool    `json:"has_key"`
	KeyHint        string  `json:"key_hint,omitempty"`
	KeyEncrypted   bool    `json:"key_encrypted"`
	Temperature    float64 `json:"temperature"`
	MaxTokens      int     `json:"max_tokens"`
	TimeoutSeconds int     `json:"timeout_seconds"`
	Source         string  `json:"source"`
	Writable       bool    `json:"writable"`
	// ReadOnlyReason 在配置文件无法载入时说明原因；环境变量主动关闭时为空。
	ReadOnlyReason string           `json:"readonly_reason,omitempty"`
	UpdatedAt      string           `json:"updated_at,omitempty"`
	Presets        []ProviderPreset `json:"presets"`
	// Fallback 备用线路快照；没有配置时 Enabled 为 false。字段始终存在，方便页面渲染。
	Fallback AISettingsFallbackView `json:"fallback"`
}

// AISettingsFallbackView 备用线路的只读快照，不含明文 Key。
type AISettingsFallbackView struct {
	Enabled      bool    `json:"enabled"`
	ProviderID   string  `json:"provider_id"`
	ProviderName string  `json:"provider_name"`
	Provider     string  `json:"provider"`
	Model        string  `json:"model"`
	BaseURL      string  `json:"base_url"`
	HasKey       bool    `json:"has_key"`
	KeyHint      string  `json:"key_hint,omitempty"`
	KeyEncrypted bool    `json:"key_encrypted"`
	Temperature  float64 `json:"temperature"`
	MaxTokens    int     `json:"max_tokens"`
	Source       string  `json:"source"`
	UpdatedAt    string  `json:"updated_at,omitempty"`
}

// SettingsStore 管理运行中的模型配置，并可选地落盘。
//
// 优先级：配置文件 > 环境变量。配置文件不存在时，使用 MINGYUN_AI_* 环境变量；
// 保存后立即热切换运行时客户端，不需要重启 API。备用线路同理：
// 网页保存的备用线路优先，其次 MINGYUN_AI_FALLBACK_* 环境变量。
type SettingsStore struct {
	mu       sync.RWMutex
	path     string
	fallback Settings
	timeout  time.Duration
	writable bool
	current  Settings
	source   string
	key      []byte
	// readOnlyReason 非空表示因故障降级为只读；与 MINGYUN_MODEL_SETTINGS=off 的主动只读区分。
	readOnlyReason string
	// envFallback 环境变量给出的备用线路；currentFallback 是当前生效的备用线路。
	envFallback     Settings
	currentFallback Settings
	fallbackSource  string
}

// NewSettingsStore 读取已有配置文件；文件不存在时使用 fallback。
// 没有传入 APP_SECRET 时，会在数据目录生成本地密钥文件，用于加密 API Key。
func NewSettingsStore(path string, fallback Config) (*SettingsStore, error) {
	return NewSettingsStoreWithSecret(path, fallback, nil)
}

// NewSettingsStoreWithSecret 使用 APP_SECRET 派生加密密钥；为空时回退本地密钥文件。
func NewSettingsStoreWithSecret(path string, fallback Config, appSecret []byte) (*SettingsStore, error) {
	timeout := fallback.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	envFallback := settingsFromConfig(LoadFallbackConfig())
	st := &SettingsStore{
		path:            strings.TrimSpace(path),
		fallback:        settingsFromConfig(fallback),
		timeout:         timeout,
		writable:        modelSettingsWritable(),
		current:         settingsFromConfig(fallback),
		source:          sourceForFallback(fallback),
		envFallback:     envFallback,
		currentFallback: envFallback,
		fallbackSource:  sourceForFallback(Config{BaseURL: envFallback.BaseURL, Model: envFallback.Model}),
	}
	if st.path == "" {
		return st, nil
	}
	if err := st.initKey(appSecret); err != nil {
		return nil, err
	}
	if err := st.load(); err != nil {
		return nil, err
	}
	return st, nil
}

// NewMemorySettings 构造不落盘的设置存储，适合测试。
func NewMemorySettings(fallback Config) *SettingsStore {
	st, _ := NewSettingsStore("", fallback)
	return st
}

// NewDegradedSettings 用于配置文件无法载入（损坏，或密文解不开）时的降级：
// 运行时回落到环境变量配置，网页只读并说明原因。
//
// 不在降级状态下接受保存：内存里“保存成功”而文件未改，重启后配置会悄悄变回去；
// 也不自动覆盖原文件，避免把还能用原密钥解开的密文冲掉。
func NewDegradedSettings(fallback Config, reason string) *SettingsStore {
	st := NewMemorySettings(fallback)
	st.writable = false
	st.readOnlyReason = strings.TrimSpace(reason)
	return st
}

func settingsFromConfig(cfg Config) Settings {
	base := NormalizeBaseURL(cfg.BaseURL)
	temperature := cfg.Temperature
	if temperature < 0 || temperature > 2 {
		temperature = defaultTemperature
	}
	maxTokens := cfg.MaxTokens
	if maxTokens <= 0 {
		maxTokens = defaultMaxTokens
	}
	maxTokens = clampInt(maxTokens, 1, maxAllowedTokens)
	return Settings{
		ProviderID:  InferProviderID(base),
		BaseURL:     base,
		APIKey:      strings.TrimSpace(cfg.APIKey),
		Model:       strings.TrimSpace(cfg.Model),
		Temperature: temperature,
		MaxTokens:   maxTokens,
	}
}

func sourceForFallback(cfg Config) string {
	if cfg.Enabled() {
		return "env"
	}
	return "none"
}

func modelSettingsWritable() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("MINGYUN_MODEL_SETTINGS"))) {
	case "off", "false", "0", "readonly", "read-only":
		return false
	default:
		return true
	}
}

func (s *SettingsStore) initKey(appSecret []byte) error {
	secret := strings.TrimSpace(string(appSecret))
	if AppSecretUsable(secret) {
		s.key = deriveSettingsKey([]byte(secret))
		return nil
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("创建模型配置目录: %w", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return fmt.Errorf("收紧模型配置目录: %w", err)
	}
	keyPath := filepath.Join(dir, settingsKeyFileName)
	data, err := os.ReadFile(keyPath)
	if err == nil {
		if len(data) != settingsKeySize {
			return fmt.Errorf("本地模型密钥 %s 长度应为 %d 字节", keyPath, settingsKeySize)
		}
		s.key = append([]byte(nil), data...)
		return nil
	}
	if !os.IsNotExist(err) {
		return fmt.Errorf("读取本地模型密钥 %s: %w", keyPath, err)
	}
	key := make([]byte, settingsKeySize)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return fmt.Errorf("生成本地模型密钥: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".ai-settings-key-*.tmp")
	if err != nil {
		return fmt.Errorf("创建本地模型密钥临时文件: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(key); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("写入本地模型密钥: %w", err)
	}
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("设置本地模型密钥权限: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("关闭本地模型密钥: %w", err)
	}
	if err := os.Rename(tmpName, keyPath); err != nil {
		return fmt.Errorf("保存本地模型密钥: %w", err)
	}
	s.key = key
	return nil
}

// AppSecretUsable 判断 APP_SECRET 能否用于派生加密密钥：至少 16 字节，且不是示例占位值。
func AppSecretUsable(secret string) bool {
	secret = strings.TrimSpace(secret)
	return len(secret) >= 16 && secret != insecureSettingsSecret
}

func deriveSettingsKey(secret []byte) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(settingsKeyContext))
	return mac.Sum(nil)
}

func (s *SettingsStore) encryptAPIKey(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	if len(s.key) != settingsKeySize {
		return "", fmt.Errorf("模型加密密钥未初始化")
	}
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return "", err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("生成模型密钥随机数: %w", err)
	}
	ciphertext := aead.Seal(nonce, nonce, []byte(plain), []byte(settingsAAD))
	return base64.RawStdEncoding.EncodeToString(ciphertext), nil
}

func (s *SettingsStore) decryptAPIKey(encoded string) (string, error) {
	if encoded == "" {
		return "", nil
	}
	if len(s.key) != settingsKeySize {
		return "", fmt.Errorf("模型加密密钥未初始化")
	}
	data, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("解析加密模型 Key: %w", err)
	}
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return "", err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := aead.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("加密模型 Key 长度不足")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plain, err := aead.Open(nil, nonce, ciphertext, []byte(settingsAAD))
	if err != nil {
		return "", fmt.Errorf("解密模型 Key 失败（APP_SECRET 或本地密钥不匹配）")
	}
	return string(plain), nil
}

func (s *SettingsStore) load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("读取模型配置 %s: %w", s.path, err)
	}
	if len(data) == 0 {
		return fmt.Errorf("模型配置 %s 为空", s.path)
	}
	var file settingsFile
	if err := json.Unmarshal(data, &file); err != nil {
		return fmt.Errorf("解析模型配置 %s: %w", s.path, err)
	}
	sett := normalizeSettings(file.Settings)
	if file.Version >= settingsFileVersion {
		if sett.APIKey != "" {
			return fmt.Errorf("模型配置 %s 仍含明文 api_key，拒绝载入", s.path)
		}
		if file.APIKeyCipher != "" {
			plain, err := s.decryptAPIKey(file.APIKeyCipher)
			if err != nil {
				return fmt.Errorf("载入模型配置 %s: %w", s.path, err)
			}
			sett.APIKey = plain
		}
	}
	// 主块为空（只保存了备用线路）时，主线路继续走环境变量。
	if sett.BaseURL != "" || sett.Model != "" {
		if sett.UpdatedAt.IsZero() {
			if info, statErr := os.Stat(s.path); statErr == nil {
				sett.UpdatedAt = info.ModTime()
			}
		}
		s.current = sett
		s.source = "file"
	}

	if file.Fallback != nil {
		fb := normalizeSettings(*file.Fallback)
		if file.Version >= settingsFileVersion {
			if fb.APIKey != "" {
				return fmt.Errorf("模型配置 %s 的备用线路仍含明文 api_key，拒绝载入", s.path)
			}
			if file.FallbackAPIKeyCipher != "" {
				plain, err := s.decryptAPIKey(file.FallbackAPIKeyCipher)
				if err != nil {
					return fmt.Errorf("载入模型配置 %s 的备用线路 Key: %w", s.path, err)
				}
				fb.APIKey = plain
			}
		}
		if fb.BaseURL != "" && fb.Model != "" {
			if fb.UpdatedAt.IsZero() {
				fb.UpdatedAt = sett.UpdatedAt
			}
			s.currentFallback = fb
			s.fallbackSource = "file"
		}
	}
	if file.Version < settingsFileVersion {
		if err := s.persistLocked(); err != nil {
			return fmt.Errorf("迁移模型配置 %s 为加密格式: %w", s.path, err)
		}
	}
	return nil
}

// normalizeSettings 规整一份从文件读出的配置，并补齐默认值。
func normalizeSettings(in Settings) Settings {
	in.BaseURL = NormalizeBaseURL(in.BaseURL)
	in.Model = strings.TrimSpace(in.Model)
	in.APIKey = strings.TrimSpace(in.APIKey)
	in.ProviderID = strings.TrimSpace(in.ProviderID)
	if in.ProviderID == "" {
		in.ProviderID = InferProviderID(in.BaseURL)
	}
	if in.Temperature < 0 || in.Temperature > 2 {
		in.Temperature = defaultTemperature
	}
	if in.MaxTokens <= 0 {
		in.MaxTokens = defaultMaxTokens
	}
	in.MaxTokens = clampInt(in.MaxTokens, 1, maxAllowedTokens)
	return in
}

// Config 返回当前生效的模型连接配置。
func (s *SettingsStore) Config() Config {
	if s == nil {
		return Config{}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.configFromLocked(s.current)
}

// FallbackConfig 返回当前生效的备用线路；没有配置时 Enabled() 为 false。
func (s *SettingsStore) FallbackConfig() Config {
	if s == nil {
		return Config{}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.configFromLocked(s.currentFallback)
}

func (s *SettingsStore) configFromLocked(sett Settings) Config {
	cfg := Config{
		BaseURL:     sett.BaseURL,
		APIKey:      sett.APIKey,
		Model:       sett.Model,
		Timeout:     s.timeout,
		MaxTokens:   sett.MaxTokens,
		Temperature: sett.Temperature,
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultTimeout
	}
	if cfg.MaxTokens <= 0 {
		cfg.MaxTokens = defaultMaxTokens
	}
	cfg.MaxTokens = clampInt(cfg.MaxTokens, 1, maxAllowedTokens)
	cfg.Temperature = clampFloat(cfg.Temperature, 0, 2)
	return cfg
}

// Settings 返回当前原始配置（含 Key），只供服务端内部使用。
func (s *SettingsStore) Settings() Settings {
	if s == nil {
		return Settings{}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current
}

// FallbackSettings 返回当前备用线路的原始配置（含 Key），只供服务端内部使用。
func (s *SettingsStore) FallbackSettings() Settings {
	if s == nil {
		return Settings{}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.currentFallback
}

// View 返回脱敏后的设置快照。
func (s *SettingsStore) View() AISettingsView {
	if s == nil {
		return AISettingsView{Writable: false, Presets: ProviderPresets(), Source: "none"}
	}
	s.mu.RLock()
	sett := s.current
	source := s.source
	writable := s.writable
	readOnlyReason := s.readOnlyReason
	updatedAt := sett.UpdatedAt
	keyReady := len(s.key) == settingsKeySize
	fb := s.currentFallback
	fbSource := s.fallbackSource
	s.mu.RUnlock()

	cfg := Config{
		BaseURL:     sett.BaseURL,
		APIKey:      sett.APIKey,
		Model:       sett.Model,
		MaxTokens:   sett.MaxTokens,
		Temperature: sett.Temperature,
	}
	preset, ok := FindProviderPreset(sett.ProviderID)
	providerName := "自定义接入"
	switch {
	case sett.BaseURL == "":
		providerName = "未接入"
	case ok:
		providerName = preset.Name
	}
	updated := ""
	if !updatedAt.IsZero() {
		updated = updatedAt.Format(time.RFC3339)
	}
	return AISettingsView{
		Enabled:        cfg.Enabled(),
		ProviderID:     sett.ProviderID,
		ProviderName:   providerName,
		Provider:       cfg.Provider(),
		Model:          sett.Model,
		BaseURL:        sett.BaseURL,
		HasKey:         sett.APIKey != "",
		KeyHint:        maskKey(sett.APIKey),
		KeyEncrypted:   source == "file" && sett.APIKey != "" && keyReady,
		Temperature:    sett.Temperature,
		MaxTokens:      sett.MaxTokens,
		TimeoutSeconds: int(s.timeout / time.Second),
		Source:         source,
		Writable:       writable,
		ReadOnlyReason: readOnlyReason,
		UpdatedAt:      updated,
		Presets:        ProviderPresets(),
		Fallback:       fallbackViewOf(fb, fbSource, keyReady),
	}
}

// fallbackViewOf 把备用线路折算成脱敏快照。
func fallbackViewOf(sett Settings, source string, keyReady bool) AISettingsFallbackView {
	cfg := Config{
		BaseURL:     sett.BaseURL,
		APIKey:      sett.APIKey,
		Model:       sett.Model,
		MaxTokens:   sett.MaxTokens,
		Temperature: sett.Temperature,
	}
	providerName := "未接入"
	if sett.BaseURL != "" {
		providerName = "自定义接入"
		if preset, ok := FindProviderPreset(sett.ProviderID); ok {
			providerName = preset.Name
		}
	}
	updated := ""
	if !sett.UpdatedAt.IsZero() {
		updated = sett.UpdatedAt.Format(time.RFC3339)
	}
	return AISettingsFallbackView{
		Enabled:      cfg.Enabled(),
		ProviderID:   sett.ProviderID,
		ProviderName: providerName,
		Provider:     cfg.Provider(),
		Model:        sett.Model,
		BaseURL:      sett.BaseURL,
		HasKey:       sett.APIKey != "",
		KeyHint:      maskKey(sett.APIKey),
		KeyEncrypted: source == "file" && sett.APIKey != "" && keyReady,
		Temperature:  sett.Temperature,
		MaxTokens:    sett.MaxTokens,
		Source:       source,
		UpdatedAt:    updated,
	}
}

// Writable 返回服务端是否允许网页修改模型配置。
func (s *SettingsStore) Writable() bool {
	if s == nil {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.writable
}

// ReadOnlyReason 返回因故障降级为只读的原因；为空表示不是故障降级。
func (s *SettingsStore) ReadOnlyReason() string {
	if s == nil {
		return ""
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.readOnlyReason
}

func (s *SettingsStore) lockedError() error {
	if reason := strings.TrimSpace(s.readOnlyReason); reason != "" {
		return fmt.Errorf("模型设置只读：%s", reason)
	}
	return fmt.Errorf("模型设置只读：已由 MINGYUN_MODEL_SETTINGS 关闭网页写入")
}

func validateTemperature(v float64) error {
	if v < 0 || v > 2 {
		return fmt.Errorf("temperature 应在 0 到 2 之间")
	}
	return nil
}

// validateSettings 校验一份配置的完整性：地址与模型必须成对出现，地址必须合法，
// 远端地址必须带 Key（本机 / 容器宿主机端点允许无 Key）。
func validateSettings(in Settings) error {
	if in.BaseURL == "" && in.Model != "" {
		return fmt.Errorf("填写模型名时必须填写接口地址")
	}
	if in.BaseURL == "" && in.APIKey != "" {
		return fmt.Errorf("清空接口地址时不能保留 API Key")
	}
	if in.BaseURL != "" && in.Model == "" {
		return fmt.Errorf("填写接口地址时必须填写模型名")
	}
	if in.BaseURL != "" {
		u, err := url.Parse(in.BaseURL)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return fmt.Errorf("接口地址不是合法 URL")
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			return fmt.Errorf("接口地址只支持 http / https")
		}
		if in.APIKey == "" && !IsLocalBaseURL(in.BaseURL) {
			return fmt.Errorf("请填写 API Key")
		}
	}
	return nil
}

// Update 校验并保存主线路配置，同时更新内存中的运行时配置。
func (s *SettingsStore) Update(in Settings) error {
	if s == nil {
		return fmt.Errorf("模型设置存储未初始化")
	}
	if err := validateTemperature(in.Temperature); err != nil {
		return err
	}
	in = normalizeSettings(in)
	if err := validateSettings(in); err != nil {
		return err
	}
	in.UpdatedAt = time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.writable {
		return s.lockedError()
	}
	previous, previousSource := s.current, s.source
	s.current = in
	s.source = "file"
	if s.path == "" {
		return nil
	}
	if err := s.persistLocked(); err != nil {
		s.current, s.source = previous, previousSource
		return err
	}
	return nil
}

// UpdateFallback 校验并保存备用线路。
//
// 备用线路必须是一条完整的接入（地址 + 模型都齐全），并且不能与当前主线路完全相同
// ——相同的线路在主线路出问题时同样会出问题。其余校验与主线路一致。
func (s *SettingsStore) UpdateFallback(in Settings) error {
	if s == nil {
		return fmt.Errorf("模型设置存储未初始化")
	}
	if err := validateTemperature(in.Temperature); err != nil {
		return err
	}
	in = normalizeSettings(in)
	if in.BaseURL == "" || in.Model == "" {
		return fmt.Errorf("备用线路需要同时填写接口地址与模型名")
	}
	if err := validateSettings(in); err != nil {
		return fmt.Errorf("备用线路%w", err)
	}
	in.UpdatedAt = time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.writable {
		return s.lockedError()
	}
	if s.current.BaseURL == in.BaseURL && s.current.Model == in.Model {
		return fmt.Errorf("备用线路不能与主线路相同")
	}
	previous, previousSource := s.currentFallback, s.fallbackSource
	s.currentFallback = in
	s.fallbackSource = "file"
	if s.path == "" {
		return nil
	}
	if err := s.persistLocked(); err != nil {
		s.currentFallback, s.fallbackSource = previous, previousSource
		return err
	}
	return nil
}

// ClearFallback 撤去网页保存的备用线路，恢复 MINGYUN_AI_FALLBACK_* 环境变量。
// 配置文件里只剩备用线路（主线路走环境变量）时，连文件一起删掉。
func (s *SettingsStore) ClearFallback() error {
	if s == nil {
		return fmt.Errorf("模型设置存储未初始化")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.writable {
		return s.lockedError()
	}
	if s.fallbackSource != "file" {
		return nil
	}
	previous, previousSource := s.currentFallback, s.fallbackSource
	s.currentFallback = s.envFallback
	s.fallbackSource = sourceForFallback(Config{BaseURL: s.envFallback.BaseURL, Model: s.envFallback.Model})
	if s.path == "" {
		return nil
	}
	if s.source != "file" {
		if err := os.Remove(s.path); err != nil && !os.IsNotExist(err) {
			s.currentFallback, s.fallbackSource = previous, previousSource
			return fmt.Errorf("删除模型配置: %w", err)
		}
		return nil
	}
	if err := s.persistLocked(); err != nil {
		s.currentFallback, s.fallbackSource = previous, previousSource
		return err
	}
	return nil
}

// Clear 删除网页保存的配置（连同网页保存的备用线路），恢复环境变量作为兜底。
func (s *SettingsStore) Clear() error {
	if s == nil {
		return fmt.Errorf("模型设置存储未初始化")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.writable {
		return s.lockedError()
	}
	if s.path != "" {
		if err := os.Remove(s.path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("删除模型配置: %w", err)
		}
	}
	s.current = s.fallback
	s.source = sourceForFallback(Config{
		BaseURL: s.fallback.BaseURL,
		Model:   s.fallback.Model,
	})
	s.currentFallback = s.envFallback
	s.fallbackSource = sourceForFallback(Config{
		BaseURL: s.envFallback.BaseURL,
		Model:   s.envFallback.Model,
	})
	return nil
}

func (s *SettingsStore) persistLocked() error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("创建模型配置目录: %w", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return fmt.Errorf("收紧模型配置目录: %w", err)
	}
	file := settingsFile{Version: settingsFileVersion}
	if s.source == "file" {
		apiKeyCipher, err := s.encryptAPIKey(s.current.APIKey)
		if err != nil {
			return err
		}
		file.Settings = s.current
		file.Settings.APIKey = ""
		file.APIKeyCipher = apiKeyCipher
	}
	if s.fallbackSource == "file" {
		apiKeyCipher, err := s.encryptAPIKey(s.currentFallback.APIKey)
		if err != nil {
			return err
		}
		file.Fallback = new(Settings)
		*file.Fallback = s.currentFallback
		file.Fallback.APIKey = ""
		file.FallbackAPIKeyCipher = apiKeyCipher
	}
	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".ai-settings-*.tmp")
	if err != nil {
		return fmt.Errorf("创建临时配置: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("写入临时配置: %w", err)
	}
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("设置配置权限: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("关闭临时配置: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		return fmt.Errorf("替换模型配置: %w", err)
	}
	return nil
}

func maskKey(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return ""
	}
	runes := []rune(key)
	if len(runes) <= 4 {
		return "已保存"
	}
	return "••••" + string(runes[len(runes)-4:])
}
