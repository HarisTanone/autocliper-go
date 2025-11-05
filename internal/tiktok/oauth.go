package tiktok

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type OAuthClient struct {
	clientKey    string
	clientSecret string
	environment  string
	redirectURI  string
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
	Scope        string `json:"scope"`
	Error        string `json:"error,omitempty"`
	ErrorDescription string `json:"error_description,omitempty"`
}

func NewOAuthClient(clientKey, clientSecret, environment, redirectURI string) *OAuthClient {
	return &OAuthClient{
		clientKey:    clientKey,
		clientSecret: clientSecret,
		environment:  environment,
		redirectURI:  redirectURI,
	}
}

func (o *OAuthClient) GetAuthURL(state string) string {
	baseURL := "https://www.tiktok.com/v2/auth/authorize/"
	// Always use production URL for OAuth
	// Sandbox URL doesn't exist for OAuth

	// Generate PKCE code verifier and challenge
	codeVerifier := generateCodeVerifier()
	codeChallenge := generateCodeChallenge(codeVerifier)

	params := url.Values{}
	params.Set("client_key", o.clientKey)
	params.Set("scope", "user.info.basic,video.upload")
	params.Set("response_type", "code")
	params.Set("redirect_uri", o.redirectURI)
	params.Set("state", state)
	params.Set("code_challenge", codeChallenge)
	params.Set("code_challenge_method", "S256")

	return baseURL + "?" + params.Encode()
}

func generateCodeVerifier() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func generateCodeChallenge(verifier string) string {
	h := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

func (o *OAuthClient) ExchangeCodeForToken(code string) (*TokenResponse, error) {
	tokenURL := "https://open-api.tiktok.com/v2/oauth/token/"
	// Use production API for token exchange

	data := map[string]string{
		"client_key":    o.clientKey,
		"client_secret": o.clientSecret,
		"code":          code,
		"grant_type":    "authorization_code",
		"redirect_uri":  o.redirectURI,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", tokenURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, err
	}

	if tokenResp.Error != "" {
		return nil, fmt.Errorf("OAuth error: %s - %s", tokenResp.Error, tokenResp.ErrorDescription)
	}

	return &tokenResp, nil
}

func (o *OAuthClient) RefreshToken(refreshToken string) (*TokenResponse, error) {
	tokenURL := "https://open-api.tiktok.com/v2/oauth/token/"
	// Use production API for refresh

	data := map[string]string{
		"client_key":    o.clientKey,
		"client_secret": o.clientSecret,
		"grant_type":    "refresh_token",
		"refresh_token": refreshToken,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", tokenURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, err
	}

	if tokenResp.Error != "" {
		return nil, fmt.Errorf("refresh error: %s - %s", tokenResp.Error, tokenResp.ErrorDescription)
	}

	return &tokenResp, nil
}