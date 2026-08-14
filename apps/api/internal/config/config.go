// Package config reads process configuration once, at startup, and fails loudly.
//
// A missing OTP pepper discovered at the first signup attempt is a production
// incident; discovered at boot it is a failed deploy.
package config

import (
	"errors"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Environment string

const (
	Development Environment = "development"
	Production  Environment = "production"
)

type Config struct {
	Environment Environment

	Addr string

	// Writer is the primary. Reader may point at a replica; when it is empty it
	// falls back to Writer, so a single-node development setup needs one URL.
	DatabaseURL     string
	ReadDatabaseURL string

	// OtpPepper keys the HMAC over stored OTP codes. A six-digit code has only
	// 10^6 preimages, so without a pepper held outside the database a dumped
	// table is reversible in milliseconds.
	OtpPepper []byte

	SessionTTL time.Duration

	// WebOrigin is the single allowed browser origin. Credentialed CORS cannot
	// use a wildcard, and getting this wrong is how a session cookie leaks.
	WebOrigin string

	// EchoOtpCode returns the code in the OTP response so the flow can be driven
	// without an SMS provider. Refused outside development — see Load.
	EchoOtpCode bool

	// TrustedProxies are the peers whose X-Forwarded-For header this service
	// believes.
	//
	// Empty by default, and that default is the safe one: an untrusted caller is
	// rate limited by the address it actually connected from, which is the only
	// thing about itself it cannot lie about. Set it to the web app's address
	// (and any load balancer in front of this service) in every environment
	// where the browser does not connect directly — which is all of them.
	TrustedProxies []netip.Prefix

	// OtpRequestsPerIP overrides the per-IP limit for one window.
	//
	// It exists because an end-to-end suite drives the whole flow from a single
	// address, which is not a shape the production limit should be tuned for.
	// The per-number limit is deliberately not configurable: that one protects a
	// real person from being used as an SMS target, and no test needs it relaxed.
	OtpRequestsPerIP int32

	// MediaStorage selects one adapter behind the same object-store boundary.
	// Local is the development default; S3 and GCS use application-default
	// credentials from their official SDKs.
	MediaStorage       string
	MediaLocalRoot     string
	MediaPublicBaseURL string
	MediaBucket        string
	MediaPrefix        string
	MediaRegion        string
	MediaEndpoint      string
	MediaPathStyle     bool
}

func Load() (Config, error) {
	source, err := newSource()
	if err != nil {
		return Config{}, err
	}
	return decode(source)
}

const (
	keyEnvironment      = "environment"
	keyAddr             = "addr"
	keyDatabaseURL      = "database_url"
	keyReadDatabaseURL  = "read_database_url"
	keyOtpPepper        = "otp_pepper"
	keySessionTTL       = "session_ttl"
	keyWebOrigin        = "web_origin"
	keyEchoOtpCode      = "echo_otp_code"
	keyTrustedProxies   = "trusted_proxies"
	keyOtpRequestsPerIP = "otp_requests_per_ip"
	keyMediaStorage     = "media_storage"
	keyMediaLocalRoot   = "media_local_root"
	keyMediaPublicURL   = "media_public_base_url"
	keyMediaBucket      = "media_bucket"
	keyMediaPrefix      = "media_prefix"
	keyMediaRegion      = "media_region"
	keyMediaEndpoint    = "media_endpoint"
	keyMediaPathStyle   = "media_path_style"
)

type environmentBinding struct {
	key          string
	environment  string
	defaultValue any
}

var environmentBindings = []environmentBinding{
	{keyEnvironment, "PRELOVED_ENV", string(Development)},
	{keyAddr, "ADDR", ":8080"},
	{keyDatabaseURL, "DATABASE_URL", nil},
	{keyReadDatabaseURL, "READ_DATABASE_URL", nil},
	{keyOtpPepper, "OTP_PEPPER", nil},
	{keySessionTTL, "SESSION_TTL", "720h"},
	{keyWebOrigin, "WEB_ORIGIN", "http://localhost:3000"},
	{keyEchoOtpCode, "OTP_ECHO", false},
	{keyTrustedProxies, "TRUSTED_PROXIES", nil},
	{keyOtpRequestsPerIP, "OTP_REQUESTS_PER_IP", "20"},
	{keyMediaStorage, "MEDIA_STORAGE", "local"},
	{keyMediaLocalRoot, "MEDIA_LOCAL_ROOT", "var/media"},
	{keyMediaPublicURL, "MEDIA_PUBLIC_BASE_URL", nil},
	{keyMediaBucket, "MEDIA_BUCKET", nil},
	{keyMediaPrefix, "MEDIA_PREFIX", nil},
	{keyMediaRegion, "MEDIA_REGION", nil},
	{keyMediaEndpoint, "MEDIA_ENDPOINT", nil},
	{keyMediaPathStyle, "MEDIA_PATH_STYLE", false},
}

func newSource() (*viper.Viper, error) {
	source := viper.New()
	for _, binding := range environmentBindings {
		if binding.defaultValue != nil {
			source.SetDefault(binding.key, binding.defaultValue)
		}
		if err := source.BindEnv(binding.key, binding.environment); err != nil {
			return nil, fmt.Errorf("bind %s: %w", binding.environment, err)
		}
	}
	return source, nil
}

func decode(source *viper.Viper) (Config, error) {
	env := Environment(source.GetString(keyEnvironment))
	if env != Development && env != Production {
		return Config{}, fmt.Errorf("PRELOVED_ENV must be development or production, got %q", env)
	}

	sessionTTL, err := time.ParseDuration(source.GetString(keySessionTTL))
	if err != nil {
		return Config{}, fmt.Errorf("SESSION_TTL: %w", err)
	}

	requestsPerIPRaw := source.GetString(keyOtpRequestsPerIP)
	requestsPerIP, err := strconv.ParseInt(requestsPerIPRaw, 10, 32)
	if err != nil || requestsPerIP < 1 {
		return Config{}, fmt.Errorf("OTP_REQUESTS_PER_IP must be a positive integer, got %q", requestsPerIPRaw)
	}

	trustedProxies, err := parseCIDRs(source.GetString(keyTrustedProxies))
	if err != nil {
		return Config{}, err
	}
	mediaStorage := source.GetString(keyMediaStorage)
	mediaPublicDefault := ""
	if mediaStorage == "local" {
		mediaPublicDefault = "http://localhost:8080/media"
	}
	mediaPublicURL := source.GetString(keyMediaPublicURL)
	if mediaPublicURL == "" {
		mediaPublicURL = mediaPublicDefault
	}

	cfg := Config{
		Environment:        env,
		TrustedProxies:     trustedProxies,
		OtpRequestsPerIP:   int32(requestsPerIP),
		Addr:               source.GetString(keyAddr),
		DatabaseURL:        source.GetString(keyDatabaseURL),
		ReadDatabaseURL:    source.GetString(keyReadDatabaseURL),
		OtpPepper:          []byte(source.GetString(keyOtpPepper)),
		SessionTTL:         sessionTTL,
		WebOrigin:          source.GetString(keyWebOrigin),
		EchoOtpCode:        source.GetBool(keyEchoOtpCode),
		MediaStorage:       mediaStorage,
		MediaLocalRoot:     source.GetString(keyMediaLocalRoot),
		MediaPublicBaseURL: mediaPublicURL,
		MediaBucket:        source.GetString(keyMediaBucket),
		MediaPrefix:        strings.Trim(source.GetString(keyMediaPrefix), "/"),
		MediaRegion:        source.GetString(keyMediaRegion),
		MediaEndpoint:      source.GetString(keyMediaEndpoint),
		MediaPathStyle:     source.GetBool(keyMediaPathStyle),
	}

	// Collected, not first-error: a fresh checkout is usually missing more than
	// one variable, and finding them one deploy at a time is miserable.
	var missing []string
	if cfg.DatabaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if len(cfg.OtpPepper) < 32 && cfg.Environment == Production {
		missing = append(missing, "OTP_PEPPER (at least 32 bytes)")
	}
	if len(missing) > 0 {
		return Config{}, errors.New("missing configuration: " + strings.Join(missing, ", "))
	}
	if cfg.MediaStorage != "local" && cfg.MediaStorage != "s3" && cfg.MediaStorage != "gcs" {
		return Config{}, fmt.Errorf("MEDIA_STORAGE must be local, s3, or gcs, got %q", cfg.MediaStorage)
	}
	if cfg.MediaStorage != "local" && cfg.MediaBucket == "" {
		return Config{}, errors.New("missing configuration: MEDIA_BUCKET")
	}
	if cfg.MediaStorage == "s3" && cfg.MediaRegion == "" {
		return Config{}, errors.New("missing configuration: MEDIA_REGION")
	}

	if cfg.EchoOtpCode && env != Development {
		return Config{}, errors.New("OTP_ECHO returns the login code to the caller and is refused outside development")
	}
	if len(cfg.OtpPepper) == 0 {
		// Development only, and deliberately constant: a random per-boot pepper
		// would invalidate every in-flight code on reload.
		cfg.OtpPepper = []byte("development-otp-pepper-not-a-secret")
	}
	if cfg.ReadDatabaseURL == "" {
		cfg.ReadDatabaseURL = cfg.DatabaseURL
	}
	return cfg, nil
}

// parseCIDRs reads a comma-separated list of networks. A bare address is
// accepted and read as a single-host network, because "127.0.0.1" is what
// someone writes and "127.0.0.1/32" is what they meant.
func parseCIDRs(raw string) ([]netip.Prefix, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}

	var networks []netip.Prefix
	for _, entry := range strings.Split(raw, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if network, err := netip.ParsePrefix(entry); err == nil {
			networks = append(networks, network)
			continue
		}
		addr, err := netip.ParseAddr(entry)
		if err != nil {
			return nil, fmt.Errorf("TRUSTED_PROXIES: %q is not an address or a CIDR block", entry)
		}
		networks = append(networks, netip.PrefixFrom(addr, addr.BitLen()))
	}
	return networks, nil
}
