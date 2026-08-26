package config

import (
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/spf13/viper"
)

func TestDecodeAppliesDevelopmentDefaults(t *testing.T) {
	source := configuredSource(t)

	cfg, err := decode(source)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Environment != Development || cfg.Addr != ":8080" || cfg.SessionTTL != 720*time.Hour {
		t.Fatalf("development defaults = %+v", cfg)
	}
	if cfg.MediaStorage != "local" || cfg.MediaLocalRoot != "var/media" {
		t.Fatalf("local media defaults = %q/%q", cfg.MediaStorage, cfg.MediaLocalRoot)
	}
	if cfg.MediaPublicBaseURL != "http://localhost:8080/media" {
		t.Fatalf("media public URL = %q", cfg.MediaPublicBaseURL)
	}
	if cfg.VerificationStorage != "local" || cfg.VerificationLocalRoot != "var/verification" {
		t.Fatalf("private verification storage = %q/%q", cfg.VerificationStorage, cfg.VerificationLocalRoot)
	}
	if cfg.AIProvider != "ollama" || cfg.AIModel != "qwen3-vl:4b-instruct" || cfg.AITimeout != 30*time.Second {
		t.Fatalf("development AI = %q/%q (%s)", cfg.AIProvider, cfg.AIModel, cfg.AITimeout)
	}
	if cfg.ReadDatabaseURL != cfg.DatabaseURL {
		t.Fatalf("read database = %q, want writer", cfg.ReadDatabaseURL)
	}
	if cfg.RedisURL != "redis://localhost:6380/0" {
		t.Fatalf("redis URL = %q", cfg.RedisURL)
	}
	if len(cfg.OtpPepper) == 0 {
		t.Fatal("development OTP pepper was not supplied")
	}
}

func TestDecodeReadsTypedOverrides(t *testing.T) {
	source := configuredSource(t)
	source.Set(keyAddr, ":9090")
	source.Set(keySessionTTL, "24h")
	source.Set(keyEchoOtpCode, true)
	source.Set(keyOtpRequestsPerIP, "75")
	source.Set(keyTrustedProxies, "127.0.0.1,10.0.0.0/8")
	source.Set(keyMediaPathStyle, true)

	cfg, err := decode(source)
	if err != nil {
		t.Fatal(err)
	}
	wantProxies := []netip.Prefix{
		netip.MustParsePrefix("127.0.0.1/32"),
		netip.MustParsePrefix("10.0.0.0/8"),
	}
	if cfg.Addr != ":9090" || cfg.SessionTTL != 24*time.Hour || !cfg.EchoOtpCode || cfg.OtpRequestsPerIP != 75 {
		t.Fatalf("typed overrides = %+v", cfg)
	}
	if len(cfg.TrustedProxies) != len(wantProxies) {
		t.Fatalf("trusted proxies = %v", cfg.TrustedProxies)
	}
	for index := range wantProxies {
		if cfg.TrustedProxies[index] != wantProxies[index] {
			t.Fatalf("trusted proxy %d = %v, want %v", index, cfg.TrustedProxies[index], wantProxies[index])
		}
	}
	if !cfg.MediaPathStyle {
		t.Fatal("MEDIA_PATH_STYLE was not decoded")
	}
}

func TestDecodeValidatesCloudStorage(t *testing.T) {
	tests := []struct {
		name    string
		storage string
		bucket  string
		region  string
		want    string
	}{
		{"unknown provider", "azure", "", "", "MEDIA_STORAGE must be local, s3, or gcs"},
		{"S3 bucket", "s3", "", "ap-south-1", "MEDIA_BUCKET"},
		{"S3 region", "s3", "preloved-media", "", "MEDIA_REGION"},
		{"GCS bucket", "gcs", "", "", "MEDIA_BUCKET"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := configuredSource(t)
			source.Set(keyMediaStorage, test.storage)
			source.Set(keyMediaBucket, test.bucket)
			source.Set(keyMediaRegion, test.region)
			_, err := decode(source)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestDecodeKeepsProductionSafetyGates(t *testing.T) {
	source := configuredSource(t)
	source.Set(keyEnvironment, string(Production))
	source.Set(keyOtpPepper, "short")
	source.Set(keyEchoOtpCode, true)
	source.Set(keyAIProvider, "dashscope")
	source.Set(keyAIAPIKey, "test-key")
	source.Set(keyAIBaseURL, "https://example.test/v1")

	_, err := decode(source)
	if err == nil || !strings.Contains(err.Error(), "OTP_PEPPER") {
		t.Fatalf("short production pepper error = %v", err)
	}

	source.Set(keyOtpPepper, strings.Repeat("p", 32))
	_, err = decode(source)
	if err == nil || !strings.Contains(err.Error(), "OTP_ECHO") {
		t.Fatalf("production OTP echo error = %v", err)
	}
}

func TestDecodeKeepsProductionAIWithinTenSeconds(t *testing.T) {
	source := configuredSource(t)
	source.Set(keyEnvironment, string(Production))
	source.Set(keyOtpPepper, strings.Repeat("p", 32))
	source.Set(keyAIProvider, "dashscope")
	source.Set(keyAIAPIKey, "test-key")
	source.Set(keyAIBaseURL, "https://example.test/v1")
	source.Set(keyAITimeout, "30s")

	_, err := decode(source)
	if err == nil || !strings.Contains(err.Error(), "at most 10s") {
		t.Fatalf("production AI timeout error = %v", err)
	}
}

func TestDecodeAcceptsGeminiInProduction(t *testing.T) {
	source := configuredSource(t)
	source.Set(keyEnvironment, string(Production))
	source.Set(keyOtpPepper, strings.Repeat("p", 32))
	source.Set(keyAIProvider, "gemini")
	source.Set(keyAIAPIKey, "test-key")
	source.Set(keyAIBaseURL, "https://generativelanguage.googleapis.com/v1beta/openai")
	source.Set(keyAIModel, "gemini-2.5-flash")

	cfg, err := decode(source)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AIProvider != "gemini" || cfg.AIModel != "gemini-2.5-flash" {
		t.Fatalf("production AI = %q/%q", cfg.AIProvider, cfg.AIModel)
	}
}

func TestLoadReadsBoundEnvironmentVariables(t *testing.T) {
	for _, binding := range environmentBindings {
		t.Setenv(binding.environment, "")
	}
	t.Setenv("DATABASE_URL", "postgres://environment/preloved")
	t.Setenv("ADDR", ":7070")
	t.Setenv("MEDIA_PREFIX", "/catalogue/")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DatabaseURL != "postgres://environment/preloved" || cfg.Addr != ":7070" || cfg.MediaPrefix != "catalogue" {
		t.Fatalf("environment config = %+v", cfg)
	}
}

func configuredSource(t *testing.T) *viper.Viper {
	t.Helper()
	source := viper.New()
	for _, binding := range environmentBindings {
		if binding.defaultValue != nil {
			source.SetDefault(binding.key, binding.defaultValue)
		}
	}
	source.Set(keyDatabaseURL, "postgres://test/preloved")
	return source
}
