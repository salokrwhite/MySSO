package captcha

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mojocn/base64Captcha"

	"mysso/backend/internal/infra/runtimekv"
)

const (
	DefaultTTL       = 5 * time.Minute
	MaxTTL           = 15 * time.Minute
	ChallengeTTL     = 2 * time.Minute
	MaxChallengeTTL  = 5 * time.Minute
	contextMaxLength = 1024
)

var (
	ErrDisabled         = errors.New("captcha is disabled")
	ErrInvalid          = errors.New("captcha is invalid or expired")
	ErrInvalidChallenge = errors.New("captcha challenge is invalid or expired")
	ErrChallengeUsed    = errors.New("captcha challenge is already used")
)

type Settings struct {
	Enabled            bool
	Height             int
	Width              int
	Mode               int
	ComplexOfNoiseText int
	ComplexOfNoiseDot  int
	IsShowHollowLine   bool
	IsShowNoiseDot     bool
	IsShowNoiseText    bool
	IsShowSlimeLine    bool
	IsShowSineLine     bool
	Length             int
	TTL                time.Duration
}

type Response struct {
	Image  string `json:"image"`
	Ticket string `json:"ticket"`
}

type ChallengeRequest struct {
	Flow    string
	Purpose string
	Target  string
	Subject string
	IP      string
}

type ChallengeResponse struct {
	Challenge string `json:"challenge"`
	Sign      string `json:"sign"`
	ExpiresAt int64  `json:"expires_at"`
}

type storedTicket struct {
	Answer      string `json:"a"`
	ChallengeID string `json:"c"`
	ExpiresAt   int64  `json:"e"`
}

type storedChallenge struct {
	ContextHash string `json:"h"`
	ExpiresAt   int64  `json:"e"`
}

type Service struct {
	secret []byte
}

func NewService(secret string) *Service {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		secret = runtimeSecret()
	}
	return &Service{
		secret: []byte(secret),
	}
}

func runtimeSecret() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return uuid.NewString()
	}
	return base64.RawURLEncoding.EncodeToString(buf)
}

func NormalizeSettings(settings Settings) Settings {
	if settings.Height < 32 {
		settings.Height = 32
	}
	if settings.Height > 160 {
		settings.Height = 160
	}
	if settings.Width < 96 {
		settings.Width = 96
	}
	if settings.Width > 480 {
		settings.Width = 480
	}
	if settings.Mode < 0 || settings.Mode > 3 {
		settings.Mode = 3
	}
	if settings.ComplexOfNoiseText < 0 {
		settings.ComplexOfNoiseText = 0
	}
	if settings.ComplexOfNoiseText > 10 {
		settings.ComplexOfNoiseText = 10
	}
	if settings.ComplexOfNoiseDot < 0 {
		settings.ComplexOfNoiseDot = 0
	}
	if settings.ComplexOfNoiseDot > 10 {
		settings.ComplexOfNoiseDot = 10
	}
	if settings.Length < 4 {
		settings.Length = 4
	}
	if settings.Length > 8 {
		settings.Length = 8
	}
	if settings.TTL <= 0 {
		settings.TTL = DefaultTTL
	}
	if settings.TTL > MaxTTL {
		settings.TTL = MaxTTL
	}
	return settings
}

func (s *Service) CreateChallenge(req ChallengeRequest, ttl time.Duration) (*ChallengeResponse, error) {
	contextHash := req.contextHash()
	if contextHash == "" {
		return nil, ErrInvalidChallenge
	}
	if ttl <= 0 {
		ttl = ChallengeTTL
	}
	if ttl > MaxChallengeTTL {
		ttl = MaxChallengeTTL
	}
	id, err := randomTicket()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	expiresAt := now.Add(ttl)

	payload, err := json.Marshal(storedChallenge{
		ContextHash: contextHash,
		ExpiresAt:   expiresAt.Unix(),
	})
	if err != nil {
		return nil, err
	}
	runtimekv.Default().SetEphemeral("captcha_ch", id, payload, ttl+MaxTTL)

	return &ChallengeResponse{
		Challenge: id,
		Sign:      s.sign(id, contextHash, expiresAt.Unix()),
		ExpiresAt: expiresAt.Unix(),
	}, nil
}

func (s *Service) Generate(settings Settings, challengeID, sign string, req ChallengeRequest) (*Response, error) {
	settings = NormalizeSettings(settings)
	if !settings.Enabled {
		return nil, ErrDisabled
	}
	contextHash := req.contextHash()
	if contextHash == "" {
		return nil, ErrInvalidChallenge
	}
	challengeID = strings.TrimSpace(challengeID)
	sign = strings.TrimSpace(sign)
	if challengeID == "" || sign == "" {
		return nil, ErrInvalidChallenge
	}

	now := time.Now().UTC()
	rawCh, ok := runtimekv.Default().GetEphemeral("captcha_ch", challengeID)
	if !ok {
		return nil, ErrInvalidChallenge
	}
	var challenge storedChallenge
	if err := json.Unmarshal(rawCh, &challenge); err != nil {
		return nil, ErrInvalidChallenge
	}
	if now.Unix() > challenge.ExpiresAt || challenge.ContextHash != contextHash {
		return nil, ErrInvalidChallenge
	}
	if !s.verifySign(challengeID, contextHash, challenge.ExpiresAt, sign) {
		return nil, ErrInvalidChallenge
	}
	if !runtimekv.Default().MarkNonceIfNew("captcha_gen", challengeID, settings.TTL+MaxChallengeTTL) {
		return nil, ErrChallengeUsed
	}

	config := base64Captcha.ConfigCharacter{
		Height:             settings.Height,
		Width:              settings.Width,
		Mode:               settings.Mode,
		ComplexOfNoiseText: settings.ComplexOfNoiseText,
		ComplexOfNoiseDot:  settings.ComplexOfNoiseDot,
		IsShowHollowLine:   settings.IsShowHollowLine,
		IsShowNoiseDot:     settings.IsShowNoiseDot,
		IsShowNoiseText:    settings.IsShowNoiseText,
		IsShowSlimeLine:    settings.IsShowSlimeLine,
		IsShowSineLine:     settings.IsShowSineLine,
		CaptchaLen:         settings.Length,
	}
	charItem := base64Captcha.EngineCharCreate(config)
	ticket, err := randomTicket()
	if err != nil {
		return nil, err
	}

	tkPayload, err := json.Marshal(storedTicket{
		Answer:      strings.ToLower(strings.TrimSpace(charItem.VerifyValue)),
		ChallengeID: challengeID,
		ExpiresAt:   now.Add(settings.TTL).Unix(),
	})
	if err != nil {
		return nil, err
	}
	runtimekv.Default().SetEphemeral("captcha_tk", ticket, tkPayload, settings.TTL)

	return &Response{
		Image:  base64Captcha.CaptchaWriteToBase64Encoding(charItem),
		Ticket: ticket,
	}, nil
}

func (s *Service) Verify(ticket, answer, challengeID, sign string, req ChallengeRequest) bool {
	ticket = strings.TrimSpace(ticket)
	answer = strings.ToLower(strings.TrimSpace(answer))
	challengeID = strings.TrimSpace(challengeID)
	sign = strings.TrimSpace(sign)
	contextHash := req.contextHash()
	if ticket == "" || answer == "" || challengeID == "" || sign == "" || contextHash == "" {
		return false
	}

	now := time.Now().UTC()
	// Check challenge context and signature BEFORE consuming the ticket so multi-flow checks
	// (e.g. risk_login vs mfa_login in handleLogin) do not destroy a valid ticket for the sibling flow.
	rawCh, ok := runtimekv.Default().GetEphemeral("captcha_ch", challengeID)
	if !ok {
		return false
	}
	var challenge storedChallenge
	if err := json.Unmarshal(rawCh, &challenge); err != nil {
		return false
	}
	if challenge.ContextHash != contextHash || !s.verifySign(challengeID, contextHash, challenge.ExpiresAt, sign) {
		return false
	}

	// Atomically consume both ticket and challenge so each proof can succeed at most once across all nodes.
	rawTk, ok := runtimekv.Default().GetAndDeleteEphemeral("captcha_tk", ticket)
	if !ok {
		return false
	}
	runtimekv.Default().DeleteEphemeral("captcha_ch", challengeID)

	var item storedTicket
	if err := json.Unmarshal(rawTk, &item); err != nil {
		return false
	}
	if now.Unix() > item.ExpiresAt || item.ChallengeID != challengeID {
		return false
	}
	return item.Answer == answer
}

func (s *Service) sign(challengeID, contextHash string, expiresAt int64) string {
	mac := hmac.New(sha256.New, s.secret)
	_, _ = mac.Write([]byte(fmt.Sprintf("%s.%s.%d", challengeID, contextHash, expiresAt)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (s *Service) verifySign(challengeID, contextHash string, expiresAt int64, sign string) bool {
	expected, err := base64.RawURLEncoding.DecodeString(s.sign(challengeID, contextHash, expiresAt))
	if err != nil {
		return false
	}
	actual, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(sign))
	if err != nil {
		return false
	}
	return hmac.Equal(actual, expected)
}

func ipSubnetPrefix(rawIP string) string {
	trimmed := strings.TrimSpace(rawIP)
	if trimmed == "" {
		return ""
	}
	ip := net.ParseIP(trimmed)
	if ip == nil {
		return strings.ToLower(trimmed)
	}
	if v4 := ip.To4(); v4 != nil {
		masked := v4.Mask(net.CIDRMask(24, 32))
		return masked.String() + "/24"
	}
	masked := ip.Mask(net.CIDRMask(48, 128))
	return masked.String() + "/48"
}

func (r ChallengeRequest) contextHash() string {
	flow := normalizeContextPart(r.Flow)
	purpose := normalizeContextPart(r.Purpose)
	target := normalizeContextPart(r.Target)
	subject := normalizeContextPart(r.Subject)
	subnet := ipSubnetPrefix(r.IP)
	if flow == "" || purpose == "" || target == "" {
		return ""
	}
	raw := strings.Join([]string{flow, purpose, target, subject, subnet}, "\x00")
	if len(raw) > contextMaxLength {
		return ""
	}
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func normalizeContextPart(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func randomTicket() (string, error) {
	var buf [24]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf[:]), nil
}
