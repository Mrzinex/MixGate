package notify

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"mixgate/internal/database"
)

const (
	KeySMTPEnabled      = "notify_smtp_enabled"
	KeySMTPHost         = "notify_smtp_host"
	KeySMTPPort         = "notify_smtp_port"
	KeySMTPUsername     = "notify_smtp_username"
	KeySMTPPassword     = "notify_smtp_password"
	KeySMTPFromAddress  = "notify_smtp_from_address"
	KeySMTPFromName     = "notify_smtp_from_name"
	KeySMTPRecipients   = "notify_smtp_recipients"
	KeySMTPEncryption   = "notify_smtp_encryption"
	KeyDiscordEnabled   = "notify_discord_enabled"
	KeyDiscordWebhook   = "notify_discord_webhook_url"
	KeyEventAdminLogin  = "notify_on_admin_login"
	KeyEventNodeOffline = "notify_on_node_offline"
	KeyEventBackup      = "notify_on_backup_result"
	KeyEventExpiry      = "notify_on_client_expiry"
	KeyEventSpike       = "notify_on_traffic_spike"
	KeySpikeEnabled     = "notify_spike_enabled"
	KeySpikeThresholdGB = "notify_spike_threshold_gb"
	KeySpikeWindowMin   = "notify_spike_window_minutes"
	KeySpikeCooldownMin = "notify_spike_cooldown_minutes"
)

type SMTPConfig struct {
	Enabled     bool   `json:"enabled"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Username    string `json:"username"`
	Password    string `json:"password,omitempty"`
	HasPassword bool   `json:"has_password"`
	FromAddress string `json:"from_address"`
	FromName    string `json:"from_name"`
	Recipients  string `json:"recipients"`
	Encryption  string `json:"encryption"`
}

type DiscordConfig struct {
	Enabled          bool   `json:"enabled"`
	WebhookURL       string `json:"webhook_url,omitempty"`
	HasWebhookURL    bool   `json:"has_webhook_url"`
	WebhookURLMasked string `json:"webhook_url_masked"`
}

type EventToggles struct {
	OnAdminLogin   bool `json:"on_admin_login"`
	OnNodeOffline  bool `json:"on_node_offline"`
	OnBackupResult bool `json:"on_backup_result"`
	OnClientExpiry bool `json:"on_client_expiry"`
	OnTrafficSpike bool `json:"on_traffic_spike"`
}

type TrafficSpikeConfig struct {
	Enabled         bool    `json:"enabled"`
	ThresholdGB     float64 `json:"threshold_gb"`
	WindowMinutes   int     `json:"window_minutes"`
	CooldownMinutes int     `json:"cooldown_minutes"`
}

type Settings struct {
	SMTP         SMTPConfig         `json:"smtp"`
	Discord      DiscordConfig      `json:"discord"`
	Events       EventToggles       `json:"events"`
	TrafficSpike TrafficSpikeConfig `json:"traffic_spike"`
}

func DefaultSettings() Settings {
	return Settings{
		SMTP: SMTPConfig{
			Port:       587,
			FromName:   "MixGate",
			Encryption: "starttls",
		},
		Events: EventToggles{
			OnAdminLogin:   false,
			OnNodeOffline:  true,
			OnBackupResult: true,
			OnClientExpiry: true,
			OnTrafficSpike: true,
		},
		TrafficSpike: TrafficSpikeConfig{
			Enabled:         false,
			ThresholdGB:     10,
			WindowMinutes:   60,
			CooldownMinutes: 60,
		},
	}
}

func MaskWebhookURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return "https://****"
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) >= 3 && parts[0] == "api" && parts[1] == "webhooks" {
		id := parts[2]
		if len(id) > 4 {
			id = id[:4] + "****"
		}
		return fmt.Sprintf("%s://%s/api/webhooks/%s/****", u.Scheme, u.Host, id)
	}
	return fmt.Sprintf("%s://%s/****", u.Scheme, u.Host)
}

func (s Settings) Redacted() Settings {
	out := s
	out.SMTP.HasPassword = strings.TrimSpace(s.SMTP.Password) != ""
	out.SMTP.Password = ""
	out.Discord.HasWebhookURL = strings.TrimSpace(s.Discord.WebhookURL) != ""
	out.Discord.WebhookURLMasked = MaskWebhookURL(s.Discord.WebhookURL)
	out.Discord.WebhookURL = ""
	return out
}

func LoadSettings(ctx context.Context, store *database.Store) Settings {
	cfg := DefaultSettings()
	if store == nil {
		return cfg
	}
	getBool := func(key string, def bool) bool {
		raw := strings.TrimSpace(store.GetSettingOrDefault(ctx, key, strconv.FormatBool(def)))
		return strings.EqualFold(raw, "true") || raw == "1"
	}
	cfg.SMTP.Enabled = getBool(KeySMTPEnabled, false)
	cfg.SMTP.Host = strings.TrimSpace(store.GetSettingOrDefault(ctx, KeySMTPHost, ""))
	if p, err := strconv.Atoi(strings.TrimSpace(store.GetSettingOrDefault(ctx, KeySMTPPort, "587"))); err == nil && p >= 1 && p <= 65535 {
		cfg.SMTP.Port = p
	}
	cfg.SMTP.Username = strings.TrimSpace(store.GetSettingOrDefault(ctx, KeySMTPUsername, ""))
	cfg.SMTP.Password = store.GetSettingOrDefault(ctx, KeySMTPPassword, "")
	cfg.SMTP.HasPassword = strings.TrimSpace(cfg.SMTP.Password) != ""
	cfg.SMTP.FromAddress = strings.TrimSpace(store.GetSettingOrDefault(ctx, KeySMTPFromAddress, ""))
	cfg.SMTP.FromName = strings.TrimSpace(store.GetSettingOrDefault(ctx, KeySMTPFromName, "MixGate"))
	if cfg.SMTP.FromName == "" {
		cfg.SMTP.FromName = "MixGate"
	}
	cfg.SMTP.Recipients = strings.TrimSpace(store.GetSettingOrDefault(ctx, KeySMTPRecipients, ""))
	enc := strings.ToLower(strings.TrimSpace(store.GetSettingOrDefault(ctx, KeySMTPEncryption, "starttls")))
	if enc != "starttls" && enc != "tls" && enc != "none" {
		enc = "starttls"
	}
	cfg.SMTP.Encryption = enc

	cfg.Discord.Enabled = getBool(KeyDiscordEnabled, false)
	cfg.Discord.WebhookURL = strings.TrimSpace(store.GetSettingOrDefault(ctx, KeyDiscordWebhook, ""))
	cfg.Discord.HasWebhookURL = cfg.Discord.WebhookURL != ""
	cfg.Discord.WebhookURLMasked = MaskWebhookURL(cfg.Discord.WebhookURL)

	cfg.Events.OnAdminLogin = getBool(KeyEventAdminLogin, false)
	cfg.Events.OnNodeOffline = getBool(KeyEventNodeOffline, true)
	cfg.Events.OnBackupResult = getBool(KeyEventBackup, true)
	cfg.Events.OnClientExpiry = getBool(KeyEventExpiry, true)
	cfg.Events.OnTrafficSpike = getBool(KeyEventSpike, true)

	cfg.TrafficSpike.Enabled = getBool(KeySpikeEnabled, false)
	if gb, err := strconv.ParseFloat(strings.TrimSpace(store.GetSettingOrDefault(ctx, KeySpikeThresholdGB, "10")), 64); err == nil && gb > 0 {
		cfg.TrafficSpike.ThresholdGB = gb
	}
	if wm, err := strconv.Atoi(strings.TrimSpace(store.GetSettingOrDefault(ctx, KeySpikeWindowMin, "60"))); err == nil && wm >= 5 && wm <= 1440 {
		cfg.TrafficSpike.WindowMinutes = wm
	}
	if cm, err := strconv.Atoi(strings.TrimSpace(store.GetSettingOrDefault(ctx, KeySpikeCooldownMin, "60"))); err == nil && cm >= 5 && cm <= 1440 {
		cfg.TrafficSpike.CooldownMinutes = cm
	}
	return cfg
}

func SaveSettings(ctx context.Context, store *database.Store, next Settings) error {
	existing := LoadSettings(ctx, store)

	password := next.SMTP.Password
	if strings.TrimSpace(password) == "" {
		password = existing.SMTP.Password
	}
	webhookURL := strings.TrimSpace(next.Discord.WebhookURL)
	if webhookURL == "" || strings.Contains(webhookURL, "****") {
		webhookURL = existing.Discord.WebhookURL
	}

	port := next.SMTP.Port
	if port < 1 || port > 65535 {
		port = 587
	}
	fromName := strings.TrimSpace(next.SMTP.FromName)
	if fromName == "" {
		fromName = "MixGate"
	}
	enc := strings.ToLower(strings.TrimSpace(next.SMTP.Encryption))
	if enc != "starttls" && enc != "tls" && enc != "none" {
		enc = "starttls"
	}
	thresholdGB := next.TrafficSpike.ThresholdGB
	if thresholdGB <= 0 {
		thresholdGB = 10
	}
	windowMin := next.TrafficSpike.WindowMinutes
	if windowMin < 5 {
		windowMin = 60
	}
	if windowMin > 1440 {
		windowMin = 1440
	}
	cooldownMin := next.TrafficSpike.CooldownMinutes
	if cooldownMin < 5 {
		cooldownMin = 60
	}
	if cooldownMin > 1440 {
		cooldownMin = 1440
	}

	plainPairs := map[string]string{
		KeySMTPEnabled:      strconv.FormatBool(next.SMTP.Enabled),
		KeySMTPHost:         strings.TrimSpace(next.SMTP.Host),
		KeySMTPPort:         strconv.Itoa(port),
		KeySMTPUsername:     strings.TrimSpace(next.SMTP.Username),
		KeySMTPFromAddress:  strings.TrimSpace(next.SMTP.FromAddress),
		KeySMTPFromName:     fromName,
		KeySMTPRecipients:   strings.TrimSpace(next.SMTP.Recipients),
		KeySMTPEncryption:   enc,
		KeyDiscordEnabled:   strconv.FormatBool(next.Discord.Enabled),
		KeyEventAdminLogin:  strconv.FormatBool(next.Events.OnAdminLogin),
		KeyEventNodeOffline: strconv.FormatBool(next.Events.OnNodeOffline),
		KeyEventBackup:      strconv.FormatBool(next.Events.OnBackupResult),
		KeyEventExpiry:      strconv.FormatBool(next.Events.OnClientExpiry),
		KeyEventSpike:       strconv.FormatBool(next.Events.OnTrafficSpike),
		KeySpikeEnabled:     strconv.FormatBool(next.TrafficSpike.Enabled),
		KeySpikeThresholdGB: strconv.FormatFloat(thresholdGB, 'f', 2, 64),
		KeySpikeWindowMin:   strconv.Itoa(windowMin),
		KeySpikeCooldownMin: strconv.Itoa(cooldownMin),
	}
	for k, v := range plainPairs {
		if err := store.SetSetting(ctx, k, v, false); err != nil {
			return err
		}
	}
	if err := store.SetSetting(ctx, KeySMTPPassword, password, true); err != nil {
		return err
	}
	if err := store.SetSetting(ctx, KeyDiscordWebhook, webhookURL, true); err != nil {
		return err
	}
	return nil
}
