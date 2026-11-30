package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

// startMockOIDC crée un faux serveur OIDC qui répond à la découverte
func startMockOIDC(t *testing.T) *httptest.Server {
	mux := http.NewServeMux()

	// Endpoint de découverte
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"issuer":                 "http://" + r.Host,
			"authorization_endpoint": "http://" + r.Host + "/auth",
			"token_endpoint":         "http://" + r.Host + "/token",
			"jwks_uri":               "http://" + r.Host + "/jwks",
		})
	})

	// Réponse fictive pour les clés publiques (JWKS)
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"keys":[]}`)) // Vide, car on ne va pas vraiment vérifier de vrai JWT dans ce test d'init
	})

	return httptest.NewServer(mux)
}

func TestNewOIDC(t *testing.T) {
	mockServer := startMockOIDC(t)
	defer mockServer.Close()

	// On teste juste que l'initialisation (découverte) fonctionne
	o, err := NewOIDC(
		context.Background(),
		mockServer.URL, // On passe l'URL de notre faux serveur
		"test-client",
		"test-secret",
		"http://localhost/callback",
		testSecretKey,
		true,
	)

	if err != nil {
		t.Fatalf("NewOIDC() failed to initialize with mock server: %v", err)
	}

	if o == nil {
		t.Fatal("Expected OIDC instance, got nil")
	}
}

// testSecretKey is exactly MinSecretKeyLength characters long.
const testSecretKey = "test-secret-key-0123456789abcdef"

func TestNewOIDCRejectsWeakSecretKey(t *testing.T) {
	// No mock server: the key must be rejected before any network call.
	for _, key := range []string{"", "short", testSecretKey[:MinSecretKeyLength-1]} {
		_, err := NewOIDC(
			context.Background(),
			"http://127.0.0.1:0",
			"test-client",
			"test-secret",
			"http://localhost/callback",
			key,
			true,
		)
		if !errors.Is(err, ErrSecretKeyTooShort) {
			t.Errorf("NewOIDC() with a %d-character key: expected ErrSecretKeyTooShort, got %v", len(key), err)
		}
	}
}

func TestEncodeDecodeSession(t *testing.T) {
	o := &OIDC{
		secretKey: []byte("test-secret-key"),
	}

	originalSession := Session{
		Username:  "alice",
		Groups:    []string{"admins", "users"},
		ExpiresAt: time.Now().Add(time.Hour).Unix(),
	}

	encoded, err := o.encodeSession(originalSession)
	if err != nil {
		t.Fatalf("encodeSession failed: %v", err)
	}

	decoded, err := o.decodeSession(encoded)
	if err != nil {
		t.Fatalf("decodeSession failed: %v", err)
	}

	if decoded.Username != originalSession.Username {
		t.Errorf("Expected username %s, got %s", originalSession.Username, decoded.Username)
	}

	if len(decoded.Groups) != len(originalSession.Groups) {
		t.Errorf("Expected %d groups, got %d", len(originalSession.Groups), len(decoded.Groups))
	}
}

func TestDecodeInvalidSignature(t *testing.T) {
	o := &OIDC{
		secretKey: []byte("test-secret-key"),
	}

	// On essaie de décoder un cookie signé avec une autre clé
	tamperedCookie := "eyJ1c2VybmFtZSI6ImFsaWNlIn0=.invalidSignature"
	_, err := o.decodeSession(tamperedCookie)
	if err == nil {
		t.Fatal("Expected error when decoding invalid signature, got nil")
	}
}

func TestDecodeSessionExpiry(t *testing.T) {
	o := &OIDC{
		secretKey: []byte("test-secret-key"),
	}

	tests := []struct {
		name      string
		expiresAt int64
	}{
		{"expired", time.Now().Add(-time.Minute).Unix()},
		{"without expiry", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Correctly signed: only the expiry must make it fail.
			encoded, err := o.encodeSession(Session{Username: "alice", ExpiresAt: tt.expiresAt})
			if err != nil {
				t.Fatalf("encodeSession failed: %v", err)
			}
			if _, err := o.decodeSession(encoded); !errors.Is(err, ErrSessionExpired) {
				t.Fatalf("Expected ErrSessionExpired, got %v", err)
			}
		})
	}
}

func TestSetSessionCookieSignsExpiry(t *testing.T) {
	o := &OIDC{
		secretKey: []byte("test-secret-key"),
	}

	rec := httptest.NewRecorder()
	if err := o.setSessionCookie(rec, Session{Username: "alice"}); err != nil {
		t.Fatalf("setSessionCookie failed: %v", err)
	}

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("Expected 1 cookie, got %d", len(cookies))
	}

	session, err := o.decodeSession(cookies[0].Value)
	if err != nil {
		t.Fatalf("decodeSession failed: %v", err)
	}

	want := time.Now().Add(SessionDuration).Unix()
	if session.ExpiresAt < want-5 || session.ExpiresAt > want+5 {
		t.Errorf("Expected ExpiresAt around %d, got %d", want, session.ExpiresAt)
	}
}

func TestCallbackHandlerProviderError(t *testing.T) {
	exchanged := false
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		exchanged = true
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer tokenServer.Close()

	o := &OIDC{
		oauth2Config: &oauth2.Config{
			ClientID: "test-client",
			Endpoint: oauth2.Endpoint{TokenURL: tokenServer.URL},
		},
		secretKey: []byte("test-secret-key"),
	}

	req := httptest.NewRequest(http.MethodGet, "/auth/callback?state=abc&error=access_denied&error_description=User+denied", nil)
	req.AddCookie(&http.Cookie{Name: "quadboard_state", Value: "abc"})
	req.AddCookie(&http.Cookie{Name: "quadboard_pkce_verifier", Value: "verifier"})
	rec := httptest.NewRecorder()

	o.CallbackHandler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", rec.Code)
	}
	if exchanged {
		t.Error("The code must not be exchanged when the provider returned an error")
	}
}
