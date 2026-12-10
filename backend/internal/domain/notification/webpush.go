package notification

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/hkdf"
)

type PushSubscription struct {
	Endpoint string
	P256DH   string
	Auth     string
}

type PushPayload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag,omitempty"`
}

func (s *Service) EnsureVAPIDKeys(ctx context.Context) (string, string, error) {
	if s == nil {
		return "", "", errors.New("notification service not initialized")
	}

	s.vapidMu.RLock()
	if s.vapidPublicKey != "" && s.vapidPrivateKey != "" {
		pub, priv := s.vapidPublicKey, s.vapidPrivateKey
		s.vapidMu.RUnlock()
		return pub, priv, nil
	}
	s.vapidMu.RUnlock()

	s.vapidMu.Lock()
	defer s.vapidMu.Unlock()

	if s.vapidPublicKey != "" && s.vapidPrivateKey != "" {
		return s.vapidPublicKey, s.vapidPrivateKey, nil
	}

	// 1. Check explicit environment variables first
	envPub := strings.TrimSpace(os.Getenv("VAPID_PUBLIC_KEY"))
	envPriv := strings.TrimSpace(os.Getenv("VAPID_PRIVATE_KEY"))
	if envPub != "" && envPriv != "" {
		s.vapidPublicKey = envPub
		s.vapidPrivateKey = envPriv
		return envPub, envPriv, nil
	}

	// 2. Check persisted keys in system_settings
	if s.db != nil {
		var dbPub, dbPriv string
		_ = s.db.QueryRowContext(ctx, `SELECT COALESCE(value, '') FROM system_settings WHERE key = 'vapid_public_key'`).Scan(&dbPub)
		_ = s.db.QueryRowContext(ctx, `SELECT COALESCE(value, '') FROM system_settings WHERE key = 'vapid_private_key'`).Scan(&dbPriv)
		dbPub = strings.TrimSpace(dbPub)
		dbPriv = strings.TrimSpace(dbPriv)
		if dbPub != "" && dbPriv != "" {
			s.vapidPublicKey = dbPub
			s.vapidPrivateKey = dbPriv
			return dbPub, dbPriv, nil
		}
	}

	// 3. Generate a new P-256 VAPID keypair and persist to system_settings
	privKey, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return "", "", fmt.Errorf("generate VAPID key: %w", err)
	}
	pubB64 := base64.RawURLEncoding.EncodeToString(privKey.PublicKey().Bytes())
	privB64 := base64.RawURLEncoding.EncodeToString(privKey.Bytes())

	if s.db != nil {
		_, _ = s.db.ExecContext(ctx, `
			INSERT INTO system_settings (key, value, description)
			VALUES ('vapid_public_key', $1, 'Web Push VAPID Public Key (auto-generated)')
			ON CONFLICT (key) DO NOTHING
		`, pubB64)
		_, _ = s.db.ExecContext(ctx, `
			INSERT INTO system_settings (key, value, description)
			VALUES ('vapid_private_key', $1, 'Web Push VAPID Private Key (auto-generated)')
			ON CONFLICT (key) DO NOTHING
		`, privB64)

		// Re-read in case another instance inserted simultaneously
		var storedPub, storedPriv string
		_ = s.db.QueryRowContext(ctx, `SELECT COALESCE(value, '') FROM system_settings WHERE key = 'vapid_public_key'`).Scan(&storedPub)
		_ = s.db.QueryRowContext(ctx, `SELECT COALESCE(value, '') FROM system_settings WHERE key = 'vapid_private_key'`).Scan(&storedPriv)
		if strings.TrimSpace(storedPub) != "" && strings.TrimSpace(storedPriv) != "" {
			pubB64 = strings.TrimSpace(storedPub)
			privB64 = strings.TrimSpace(storedPriv)
		}
	}

	s.vapidPublicKey = pubB64
	s.vapidPrivateKey = privB64
	return pubB64, privB64, nil
}

// SendWebPushToUser delivers an RFC 8291/8292 Web Push notification to all subscribed devices of userID.
func (s *Service) SendWebPushToUser(ctx context.Context, userID uuid.UUID, payload PushPayload) (int, error) {
	if s == nil || s.db == nil || userID == uuid.Nil {
		return 0, nil
	}

	rows, err := s.db.QueryContext(
		ctx,
		`SELECT endpoint, p256dh, auth FROM push_subscriptions WHERE user_id = $1`,
		userID,
	)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	var subs []PushSubscription
	for rows.Next() {
		var sub PushSubscription
		if scanErr := rows.Scan(&sub.Endpoint, &sub.P256DH, &sub.Auth); scanErr == nil && sub.Endpoint != "" {
			subs = append(subs, sub)
		}
	}
	if len(subs) == 0 {
		return 0, nil
	}

	vapidPub, vapidPriv, err := s.EnsureVAPIDKeys(ctx)
	if err != nil {
		return 0, err
	}

	rawPayload, err := json.Marshal(payload)
	if err != nil {
		return 0, err
	}

	sent := 0
	client := &http.Client{Timeout: 8 * time.Second}
	for _, sub := range subs {
		statusCode, pushErr := sendSingleWebPush(ctx, client, sub, rawPayload, vapidPub, vapidPriv)
		if pushErr == nil {
			sent++
			continue
		}
		// Automatically prune expired / unsubscribed endpoints (404 / 410 Gone)
		if statusCode == http.StatusNotFound || statusCode == http.StatusGone {
			_, _ = s.db.ExecContext(ctx, `DELETE FROM push_subscriptions WHERE endpoint = $1`, sub.Endpoint)
		}
	}
	return sent, nil
}

func sendSingleWebPush(
	ctx context.Context,
	client *http.Client,
	sub PushSubscription,
	plaintext []byte,
	vapidPublicB64 string,
	vapidPrivateB64 string,
) (int, error) {
	body, err := encryptWebPushPayload(plaintext, sub.P256DH, sub.Auth)
	if err != nil {
		return 0, err
	}

	authHeader, err := buildVAPIDAuthHeader(sub.Endpoint, vapidPublicB64, vapidPrivateB64)
	if err != nil {
		return 0, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sub.Endpoint, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("TTL", "86400")
	req.Header.Set("Urgency", "high")
	req.Header.Set("Authorization", authHeader)

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("push endpoint returned status %d", resp.StatusCode)
	}
	return resp.StatusCode, nil
}

// encryptWebPushPayload implements RFC 8291 (Message Encryption for Web Push, aes128gcm).
func encryptWebPushPayload(plaintext []byte, uaPubB64 string, authB64 string) ([]byte, error) {
	uaPubBytes, err := decodeBase64URL(uaPubB64)
	if err != nil {
		return nil, fmt.Errorf("decode p256dh: %w", err)
	}
	authSecret, err := decodeBase64URL(authB64)
	if err != nil {
		return nil, fmt.Errorf("decode auth: %w", err)
	}

	uaPubKey, err := ecdh.P256().NewPublicKey(uaPubBytes)
	if err != nil {
		return nil, fmt.Errorf("parse client p256dh: %w", err)
	}

	asPrivKey, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate ephemeral key: %w", err)
	}
	asPubBytes := asPrivKey.PublicKey().Bytes()

	ecdhSecret, err := asPrivKey.ECDH(uaPubKey)
	if err != nil {
		return nil, fmt.Errorf("ecdh derive: %w", err)
	}

	salt := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}

	// RFC 8291 Section 3.3: IKM = HKDF(salt=auth_secret, IKM=ecdh_secret, info="WebPush: info\0" || ua_public || as_public, L=32)
	keyInfo := make([]byte, 0, len("WebPush: info\x00")+len(uaPubBytes)+len(asPubBytes))
	keyInfo = append(keyInfo, []byte("WebPush: info\x00")...)
	keyInfo = append(keyInfo, uaPubBytes...)
	keyInfo = append(keyInfo, asPubBytes...)

	ikm := make([]byte, 32)
	if _, err := io.ReadFull(hkdf.New(sha256.New, ecdhSecret, authSecret, keyInfo), ikm); err != nil {
		return nil, err
	}

	// RFC 8188 Section 2.2: CEK (16 bytes) & NONCE (12 bytes)
	cek := make([]byte, 16)
	if _, err := io.ReadFull(hkdf.New(sha256.New, ikm, salt, []byte("Content-Encoding: aes128gcm\x00")), cek); err != nil {
		return nil, err
	}
	nonce := make([]byte, 12)
	if _, err := io.ReadFull(hkdf.New(sha256.New, ikm, salt, []byte("Content-Encoding: nonce\x00")), nonce); err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	// Append final record delimiter 0x02 per RFC 8188
	padded := make([]byte, len(plaintext)+1)
	copy(padded, plaintext)
	padded[len(plaintext)] = 0x02

	ciphertext := gcm.Seal(nil, nonce, padded, nil)

	// Header: salt (16) || rs (4) || idlen (1) || keyid (65) || ciphertext
	out := make([]byte, 0, 16+4+1+len(asPubBytes)+len(ciphertext))
	out = append(out, salt...)
	rsBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(rsBuf, 4096)
	out = append(out, rsBuf...)
	out = append(out, byte(len(asPubBytes)))
	out = append(out, asPubBytes...)
	out = append(out, ciphertext...)
	return out, nil
}

// buildVAPIDAuthHeader constructs an RFC 8292 ES256 VAPID Authorization header.
func buildVAPIDAuthHeader(endpoint string, vapidPublicB64 string, vapidPrivateB64 string) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", errors.New("invalid push endpoint URL")
	}
	aud := fmt.Sprintf("%s://%s", u.Scheme, u.Host)

	subject := strings.TrimSpace(os.Getenv("VAPID_SUBJECT"))
	if subject == "" {
		subject = "mailto:siperdin@kemnaker.go.id"
	}

	privBytes, err := decodeBase64URL(vapidPrivateB64)
	if err != nil {
		return "", fmt.Errorf("decode VAPID private key: %w", err)
	}
	curve := elliptic.P256()
	d := new(big.Int).SetBytes(privBytes)
	x, y := curve.ScalarBaseMult(privBytes)
	ecdsaPriv := &ecdsa.PrivateKey{
		PublicKey: ecdsa.PublicKey{Curve: curve, X: x, Y: y},
		D:         d,
	}

	headerJSON, _ := json.Marshal(map[string]string{
		"typ": "JWT",
		"alg": "ES256",
	})
	claimsJSON, _ := json.Marshal(map[string]any{
		"aud": aud,
		"exp": time.Now().Add(12 * time.Hour).Unix(),
		"sub": subject,
	})

	signingInput := base64.RawURLEncoding.EncodeToString(headerJSON) + "." + base64.RawURLEncoding.EncodeToString(claimsJSON)
	digest := sha256.Sum256([]byte(signingInput))

	r, s, err := ecdsa.Sign(rand.Reader, ecdsaPriv, digest[:])
	if err != nil {
		return "", err
	}

	sig := make([]byte, 64)
	rBytes := r.Bytes()
	sBytes := s.Bytes()
	copy(sig[32-len(rBytes):32], rBytes)
	copy(sig[64-len(sBytes):64], sBytes)

	token := signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
	return fmt.Sprintf("vapid t=%s, k=%s", token, vapidPublicB64), nil
}

func decodeBase64URL(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimRight(s, "=")
	return base64.RawURLEncoding.DecodeString(s)
}

// --- HTTP Handlers for Web Push ---

func (h *Handler) GetVAPIDPublicKey(c echo.Context) error {
	pubKey, _, err := h.svc.EnsureVAPIDKeys(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal menyiapkan kunci Web Push")
	}
	return c.JSON(http.StatusOK, map[string]string{
		"publicKey": pubKey,
	})
}

type pushSubscribeRequest struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256DH string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

func (h *Handler) SubscribePush(c echo.Context) error {
	userIDStr, _ := c.Get("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Invalid user ID")
	}

	var req pushSubscribeRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Format langganan notifikasi tidak valid")
	}
	req.Endpoint = strings.TrimSpace(req.Endpoint)
	req.Keys.P256DH = strings.TrimSpace(req.Keys.P256DH)
	req.Keys.Auth = strings.TrimSpace(req.Keys.Auth)

	if req.Endpoint == "" || req.Keys.P256DH == "" || req.Keys.Auth == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Data langganan push tidak lengkap")
	}

	_, err = h.svc.db.ExecContext(
		c.Request().Context(),
		`INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, user_agent, updated_at)
		 VALUES ($1, $2, $3, $4, $5, NOW())
		 ON CONFLICT (endpoint) DO UPDATE
		 SET user_id = EXCLUDED.user_id,
		     p256dh = EXCLUDED.p256dh,
		     auth = EXCLUDED.auth,
		     user_agent = EXCLUDED.user_agent,
		     updated_at = NOW()`,
		userID, req.Endpoint, req.Keys.P256DH, req.Keys.Auth, c.Request().UserAgent(),
	)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal menyimpan langganan notifikasi push")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Notifikasi push aktif"})
}

type pushUnsubscribeRequest struct {
	Endpoint string `json:"endpoint"`
}

func (h *Handler) UnsubscribePush(c echo.Context) error {
	userIDStr, _ := c.Get("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Invalid user ID")
	}

	var req pushUnsubscribeRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Format permintaan tidak valid")
	}
	endpoint := strings.TrimSpace(req.Endpoint)
	if endpoint == "" {
		_, _ = h.svc.db.ExecContext(c.Request().Context(), `DELETE FROM push_subscriptions WHERE user_id = $1`, userID)
	} else {
		_, _ = h.svc.db.ExecContext(c.Request().Context(), `DELETE FROM push_subscriptions WHERE user_id = $1 AND endpoint = $2`, userID, endpoint)
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Notifikasi push dinonaktifkan"})
}

func (h *Handler) SendTestPush(c echo.Context) error {
	userIDStr, _ := c.Get("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Invalid user ID")
	}

	sent, err := h.svc.SendWebPushToUser(c.Request().Context(), userID, PushPayload{
		Title: "SIPERDIN — Notifikasi Aktif",
		Body:  "Perangkat ini berhasil terhubung dengan notifikasi push SIPERDIN Kemnaker RI.",
		URL:   "/dashboard",
		Tag:   "siperdin-test",
	})
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal mengirim notifikasi uji coba")
	}
	return c.JSON(http.StatusOK, map[string]any{
		"message": "Notifikasi uji coba terkirim",
		"sent":    sent,
	})
}
