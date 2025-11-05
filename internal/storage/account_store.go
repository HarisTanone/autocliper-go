package storage

import (
	"encoding/json"
	"fmt"
	"time"
)

// TikTok account operations using Supabase REST
func (s *SupabaseREST) CreateTikTokAccount(account *TikTokAccountDB) error {
	resp, err := s.request("POST", "tiktok_accounts", account)
	if err != nil {
		return err
	}
	
	var accounts []TikTokAccountDB
	if err := json.Unmarshal(resp, &accounts); err != nil {
		return err
	}
	
	if len(accounts) > 0 {
		account.ID = accounts[0].ID
	}
	
	return nil
}

func (s *SupabaseREST) GetTikTokAccountsByUser(userID int64) ([]TikTokAccountDB, error) {
	resp, err := s.request("GET", fmt.Sprintf("tiktok_accounts?user_id=eq.%d&enabled=eq.true", userID), nil)
	if err != nil {
		return nil, err
	}
	
	var accounts []TikTokAccountDB
	if err := json.Unmarshal(resp, &accounts); err != nil {
		return nil, err
	}
	
	return accounts, nil
}

func (s *SupabaseREST) GetTikTokAccount(accountID string) (*TikTokAccountDB, error) {
	resp, err := s.request("GET", fmt.Sprintf("tiktok_accounts?id=eq.%s", accountID), nil)
	if err != nil {
		return nil, err
	}
	
	var accounts []TikTokAccountDB
	if err := json.Unmarshal(resp, &accounts); err != nil {
		return nil, err
	}
	
	if len(accounts) == 0 {
		return nil, nil
	}
	
	return &accounts[0], nil
}

func (s *SupabaseREST) UpdateTikTokAccountToken(accountID, accessToken, refreshToken string, expiresAt time.Time) error {
	update := map[string]interface{}{
		"access_token":     accessToken,
		"refresh_token":    refreshToken,
		"token_expires_at": expiresAt,
		"updated_at":       time.Now(),
	}
	
	_, err := s.request("PATCH", fmt.Sprintf("tiktok_accounts?id=eq.%s", accountID), update)
	return err
}

// Legacy Account conversion for compatibility
func (s *SupabaseREST) GetLegacyAccounts(userID int64) ([]Account, error) {
	dbAccounts, err := s.GetTikTokAccountsByUser(userID)
	if err != nil {
		return nil, err
	}
	
	var accounts []Account
	for _, dbAccount := range dbAccounts {
		account := Account{
			ID:           dbAccount.ID,
			Username:     dbAccount.Username,
			AccessToken:  *dbAccount.AccessToken,
			RefreshToken: *dbAccount.RefreshToken,
			Enabled:      dbAccount.Enabled,
		}
		
		if dbAccount.TokenExpiresAt != nil {
			account.TokenExpiresAt = *dbAccount.TokenExpiresAt
		}
		
		// Convert pq.StringArray to []string
		if len(dbAccount.Topics) > 0 {
			account.Topics = []string(dbAccount.Topics)
		}
		if len(dbAccount.PostingTimes) > 0 {
			account.PostingTimes = []string(dbAccount.PostingTimes)
		}
		
		account.Timezone = dbAccount.Timezone
		account.MaxPostsPerDay = dbAccount.MaxPostsPerDay
		
		accounts = append(accounts, account)
	}
	
	return accounts, nil
}