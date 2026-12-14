package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	gomysql "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

var validMySQLCharsetPattern = regexp.MustCompile(`^[a-zA-Z0-9_]{1,32}$`)

type Config struct {
	Install InstallConfig
	HTTP    HTTPConfig
	DB      DBConfig
	OIDC    OIDCConfig
	SMTP    SMTPConfig
	SMS     SMSConfig
	Risk    RiskConfig
}

type InstallConfig struct {
	Enabled        bool
	AllowRemote    bool
	AllowedDBHosts []string
}

type HTTPConfig struct {
	Addr               string
	PublicBase         string
	FrontendBase       string
	DeviceCookieSecret string
	TrustedProxies     []string
}

type DBConfig struct {
	Driver   string
	URL      string
	Host     string
	Port     string
	Name     string
	User     string
	Password string
	Charset  string
}

type OIDCConfig struct {
	Issuer                   string
	AuthorizationCodeTTL     time.Duration
	AccessTokenTTL           time.Duration
	RefreshTokenTTL          time.Duration
	DefaultSigningKeyID      string
	SigningPrivateKeyPath    string
	SigningPrivateKeyPEM     string
	AdditionalVerifyKeyIDs   []string
	AdditionalVerifyKeyPaths []string
	DefaultAudience          string
	FirstPartyClientID       string
	FirstPartyClientSecret   string
	FirstPartyScope          string
	AutoApproveClientIDs     []string
	AutoApproveHosts         []string
}

type SMTPConfig struct {
	Host                string
	Port                string
	Username            string
	Password            string
	From                string
	ForceSSL            bool
	VerificationCodeTTL time.Duration
}

type SMSConfig struct {
	Provider                    string
	TemplateProvider            string
	APIBase                     string
	Username                    string
	Password                    string
	Signature                   string
	LoginTemplate               string
	RegisterTemplate            string
	ResetPasswordTemplate       string
	BindPhoneTemplate           string
	DeleteAccountTemplate       string
	AliyunAccessKeyID           string
	AliyunAccessKeySecret       string
	AliyunEndpoint              string
	AliyunRegionID              string
	AliyunSignName              string
	AliyunLoginTemplateCode     string
	AliyunRegisterTemplateCode  string
	AliyunResetTemplateCode     string
	AliyunBindPhoneTemplateCode string
	AliyunDeleteTemplateCode    string
}

type RiskConfig struct {
	IP2RegionIPv4Path string
	IP2RegionIPv6Path string
}

func Default() Config {
	_ = godotenv.Load(".env")

	publicBase := getEnv("PUBLIC_BASE_URL", "http://localhost:8080")
	frontendBase := getEnv("FRONTEND_BASE_URL", "http://localhost:5173")
	return Config{
		Install: InstallConfig{
			Enabled:        getEnvBool("INSTALL_ENABLED", false),
			AllowRemote:    getEnvBool("INSTALL_ALLOW_REMOTE", false),
			AllowedDBHosts: getEnvCSV("INSTALL_ALLOWED_DB_HOSTS"),
		},
		HTTP: HTTPConfig{
			Addr:               getEnv("HTTP_ADDR", ":8080"),
			PublicBase:         publicBase,
			FrontendBase:       frontendBase,
			DeviceCookieSecret: getEnv("DEVICE_COOKIE_SECRET", ""),
			TrustedProxies:     getEnvCSV("HTTP_TRUSTED_PROXIES"),
		},
		DB: DBConfig{
			Driver:   getEnv("DB_DRIVER", "mysql"),
			URL:      getEnv("DATABASE_URL", ""),
			Host:     getEnv("DB_HOST", "127.0.0.1"),
			Port:     getEnv("DB_PORT", "3306"),
			Name:     getEnv("DB_NAME", ""),
			User:     getEnv("DB_USER", ""),
			Password: getEnv("DB_PASSWORD", ""),
			Charset:  getEnv("DB_CHARSET", "utf8mb4"),
		},
		OIDC: OIDCConfig{
			Issuer:                   getEnv("OIDC_ISSUER", publicBase),
			AuthorizationCodeTTL:     getEnvDurationMinutes("OIDC_AUTH_CODE_TTL_MINUTES", 5),
			AccessTokenTTL:           getEnvDurationMinutes("OIDC_ACCESS_TOKEN_TTL_MINUTES", 15),
			RefreshTokenTTL:          getEnvDurationHours("OIDC_REFRESH_TOKEN_TTL_HOURS", 24),
			DefaultSigningKeyID:      getEnv("OIDC_SIGNING_KEY_ID", "default-rsa-key"),
			SigningPrivateKeyPath:    getEnv("OIDC_SIGNING_PRIVATE_KEY_PATH", "data/oidc_signing_key.pem"),
			SigningPrivateKeyPEM:     normalizePEMEnv(getEnv("OIDC_SIGNING_PRIVATE_KEY_PEM", "")),
			AdditionalVerifyKeyIDs:   getEnvCSV("OIDC_ADDITIONAL_VERIFY_KEY_IDS"),
			AdditionalVerifyKeyPaths: getEnvCSV("OIDC_ADDITIONAL_VERIFY_KEY_PATHS"),
			DefaultAudience:          getEnv("OIDC_DEFAULT_AUDIENCE", "mysso-resource"),
			FirstPartyClientID:       getEnv("OIDC_FIRST_PARTY_CLIENT_ID", "demo-client"),
			FirstPartyClientSecret:   getEnv("OIDC_FIRST_PARTY_CLIENT_SECRET", ""),
			FirstPartyScope:          getEnv("OIDC_FIRST_PARTY_SCOPE", "openid profile email gateway.read"),
			AutoApproveClientIDs:     getEnvCSV("OIDC_AUTO_APPROVE_CLIENT_IDS"),
			AutoApproveHosts:         getEnvCSV("OIDC_AUTO_APPROVE_REDIRECT_HOSTS"),
		},
		SMTP: SMTPConfig{
			Host:                getEnv("SMTP_HOST", ""),
			Port:                getEnv("SMTP_PORT", "587"),
			Username:            getEnv("SMTP_USERNAME", ""),
			Password:            getEnv("SMTP_PASSWORD", ""),
			From:                getEnv("SMTP_FROM", ""),
			ForceSSL:            getEnvBool("SMTP_FORCE_SSL", false),
			VerificationCodeTTL: getEnvDurationMinutes("SMTP_VERIFICATION_CODE_TTL_MINUTES", 10),
		},
		SMS: SMSConfig{
			Provider:                    getEnv("SMS_PROVIDER", ""),
			TemplateProvider:            getEnv("SMS_TEMPLATE_PROVIDER", ""),
			APIBase:                     getEnv("SMS_API_BASE", "http://api.smsbao.com/"),
			Username:                    getEnv("SMS_USERNAME", ""),
			Password:                    getEnv("SMS_PASSWORD", ""),
			Signature:                   getEnv("SMS_SIGNATURE", ""),
			LoginTemplate:               getEnv("SMS_LOGIN_TEMPLATE", ""),
			RegisterTemplate:            getEnv("SMS_REGISTER_TEMPLATE", ""),
			ResetPasswordTemplate:       getEnv("SMS_RESET_PASSWORD_TEMPLATE", ""),
			BindPhoneTemplate:           getEnv("SMS_BIND_PHONE_TEMPLATE", ""),
			DeleteAccountTemplate:       getEnv("SMS_DELETE_ACCOUNT_TEMPLATE", ""),
			AliyunAccessKeyID:           getEnv("ALIYUN_SMS_ACCESS_KEY_ID", ""),
			AliyunAccessKeySecret:       getEnv("ALIYUN_SMS_ACCESS_KEY_SECRET", ""),
			AliyunEndpoint:              getEnv("ALIYUN_SMS_ENDPOINT", "dypnsapi.aliyuncs.com"),
			AliyunRegionID:              getEnv("ALIYUN_SMS_REGION_ID", "cn-hangzhou"),
			AliyunSignName:              getEnv("ALIYUN_SMS_SIGN_NAME", ""),
			AliyunLoginTemplateCode:     getEnv("ALIYUN_SMS_LOGIN_TEMPLATE_CODE", ""),
			AliyunRegisterTemplateCode:  getEnv("ALIYUN_SMS_REGISTER_TEMPLATE_CODE", ""),
			AliyunResetTemplateCode:     getEnv("ALIYUN_SMS_RESET_TEMPLATE_CODE", ""),
			AliyunBindPhoneTemplateCode: getEnv("ALIYUN_SMS_BIND_PHONE_TEMPLATE_CODE", ""),
			AliyunDeleteTemplateCode:    getEnv("ALIYUN_SMS_DELETE_TEMPLATE_CODE", ""),
		},
		Risk: RiskConfig{
			IP2RegionIPv4Path: getEnv("IP2REGION_IPV4_XDB", "data/geoip/ip2region_v4.xdb"),
			IP2RegionIPv6Path: getEnv("IP2REGION_IPV6_XDB", "data/geoip/ip2region_v6.xdb"),
		},
	}
}

func (c DBConfig) IsConfigured() bool {
	if strings.TrimSpace(c.URL) != "" {
		return true
	}
	return c.Driver != "" && c.Host != "" && c.Port != "" && c.Name != "" && c.User != ""
}

func (c DBConfig) DSN() (string, error) {
	return c.DSNWithMultiStatements(false)
}

func hasUnsafeDSNToken(val string) bool {
	return strings.ContainsAny(val, "\r\n\x00")
}

func validateMySQLDatabaseName(name string) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return fmt.Errorf("database name is required")
	}
	if hasUnsafeDSNToken(trimmed) || strings.ContainsAny(trimmed, "?&;/\\") {
		return fmt.Errorf("invalid database name")
	}
	return nil
}

func (c DBConfig) DSNWithMultiStatements(enabled bool) (string, error) {
	if strings.TrimSpace(c.URL) != "" {
		return mysqlDSNFromURL(c.URL, enabled)
	}
	charset := strings.TrimSpace(c.Charset)
	if charset == "" {
		charset = "utf8mb4"
	}
	if !validMySQLCharsetPattern.MatchString(charset) {
		return "", fmt.Errorf("invalid database charset")
	}
	if err := validateMySQLDatabaseName(c.Name); err != nil {
		return "", err
	}
	host := strings.TrimSpace(c.Host)
	port := strings.TrimSpace(c.Port)
	if port == "" {
		port = "3306"
	}
	if host == "" || hasUnsafeDSNToken(host) || hasUnsafeDSNToken(port) || strings.ContainsAny(host, "@/\\?&") || strings.ContainsAny(port, "@/\\?&:") {
		return "", fmt.Errorf("invalid database host or port")
	}
	if hasUnsafeDSNToken(c.User) || hasUnsafeDSNToken(c.Password) {
		return "", fmt.Errorf("invalid database credentials")
	}

	myCfg := gomysql.NewConfig()
	myCfg.User = c.User
	myCfg.Passwd = c.Password
	myCfg.Net = "tcp"
	myCfg.Addr = net.JoinHostPort(host, port)
	myCfg.DBName = strings.TrimSpace(c.Name)
	myCfg.ParseTime = true
	myCfg.MultiStatements = enabled
	myCfg.AllowAllFiles = false
	myCfg.AllowOldPasswords = false
	myCfg.AllowCleartextPasswords = false
	myCfg.Params = map[string]string{
		"charset": charset,
	}
	return myCfg.FormatDSN(), nil
}

func mysqlDSNFromURL(raw string, multiStatements bool) (string, error) {
	if hasUnsafeDSNToken(raw) {
		return "", fmt.Errorf("invalid database url")
	}
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", err
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "mysql" {
		return "", url.InvalidHostError("unsupported database scheme: " + parsed.Scheme)
	}
	user := ""
	password := ""
	if parsed.User != nil {
		user = parsed.User.Username()
		password, _ = parsed.User.Password()
	}
	host := strings.TrimSpace(parsed.Hostname())
	port := strings.TrimSpace(parsed.Port())
	if port == "" {
		port = "3306"
	}
	if host == "" {
		return "", fmt.Errorf("database host is required")
	}
	dbName := strings.TrimPrefix(parsed.Path, "/")
	if err := validateMySQLDatabaseName(dbName); err != nil {
		return "", err
	}

	query := parsed.Query()
	charset := strings.TrimSpace(query.Get("charset"))
	if charset == "" {
		charset = "utf8mb4"
	}
	if !validMySQLCharsetPattern.MatchString(charset) {
		return "", fmt.Errorf("invalid database charset")
	}

	myCfg := gomysql.NewConfig()
	myCfg.User = user
	myCfg.Passwd = password
	myCfg.Net = "tcp"
	myCfg.Addr = net.JoinHostPort(host, port)
	myCfg.DBName = dbName
	myCfg.ParseTime = true
	myCfg.MultiStatements = multiStatements
	myCfg.AllowAllFiles = false
	myCfg.AllowOldPasswords = false
	myCfg.AllowCleartextPasswords = false
	myCfg.Params = map[string]string{
		"charset": charset,
	}

	if collation := strings.TrimSpace(query.Get("collation")); collation != "" && validMySQLCharsetPattern.MatchString(collation) {
		myCfg.Collation = collation
	}
	if locName := strings.TrimSpace(query.Get("loc")); locName != "" {
		if loc, locErr := time.LoadLocation(locName); locErr == nil {
			myCfg.Loc = loc
		}
	}
	if timeoutStr := strings.TrimSpace(query.Get("timeout")); timeoutStr != "" {
		if d, dErr := time.ParseDuration(timeoutStr); dErr == nil && d > 0 {
			myCfg.Timeout = d
		}
	}
	if rTimeoutStr := strings.TrimSpace(query.Get("readTimeout")); rTimeoutStr != "" {
		if d, dErr := time.ParseDuration(rTimeoutStr); dErr == nil && d > 0 {
			myCfg.ReadTimeout = d
		}
	}
	if wTimeoutStr := strings.TrimSpace(query.Get("writeTimeout")); wTimeoutStr != "" {
		if d, dErr := time.ParseDuration(wTimeoutStr); dErr == nil && d > 0 {
			myCfg.WriteTimeout = d
		}
	}
	if tlsVal := strings.ToLower(strings.TrimSpace(query.Get("tls"))); tlsVal == "true" || tlsVal == "preferred" {
		myCfg.TLSConfig = tlsVal
	}
	return myCfg.FormatDSN(), nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvDurationMinutes(key string, fallback int) time.Duration {
	value, err := strconv.Atoi(getEnv(key, strconv.Itoa(fallback)))
	if err != nil {
		return time.Duration(fallback) * time.Minute
	}
	return time.Duration(value) * time.Minute
}

func getEnvDurationHours(key string, fallback int) time.Duration {
	value, err := strconv.Atoi(getEnv(key, strconv.Itoa(fallback)))
	if err != nil {
		return time.Duration(fallback) * time.Hour
	}
	return time.Duration(value) * time.Hour
}

func getEnvBool(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvCSV(key string) []string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		items = append(items, part)
	}
	return items
}

func normalizePEMEnv(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	return strings.ReplaceAll(value, `\n`, "\n")
}

func (c Config) ValidateInstalledSecrets() error {
	deviceSecret := strings.TrimSpace(c.HTTP.DeviceCookieSecret)
	if deviceSecret == "" {
		return fmt.Errorf("missing DEVICE_COOKIE_SECRET")
	}
	if looksLikePlaceholderSecret(deviceSecret) {
		return fmt.Errorf("weak DEVICE_COOKIE_SECRET")
	}
	clientSecret := strings.TrimSpace(c.OIDC.FirstPartyClientSecret)
	if clientSecret == "" {
		return fmt.Errorf("missing OIDC_FIRST_PARTY_CLIENT_SECRET")
	}
	if looksLikePlaceholderSecret(clientSecret) {
		return fmt.Errorf("weak OIDC_FIRST_PARTY_CLIENT_SECRET")
	}
	return nil
}

func looksLikePlaceholderSecret(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	return value == "demo-secret" || value == "123456" || strings.Contains(value, "change-me")
}

func (c Config) ValidateInstallSecurity(installed bool) error {
	if installed || !c.Install.Enabled {
		return nil
	}
	return nil
}
