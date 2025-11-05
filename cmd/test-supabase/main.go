package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	
	supabaseURL := os.Getenv("SUPABASE_URL")
	serviceKey := os.Getenv("SUPABASE_SERVICE_KEY")
	
	if supabaseURL == "" || serviceKey == "" {
		fmt.Println("❌ Missing SUPABASE_URL or SUPABASE_SERVICE_KEY")
		return
	}
	
	// Test REST API connection
	url := supabaseURL + "/rest/v1/"
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Printf("❌ Failed to create request: %v\n", err)
		return
	}
	
	req.Header.Set("Authorization", "Bearer "+serviceKey)
	req.Header.Set("apikey", serviceKey)
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("❌ Failed to connect: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	body, _ := io.ReadAll(resp.Body)
	
	if resp.StatusCode == 200 {
		fmt.Println("✅ Supabase REST API connection successful!")
		
		// Test creating a user
		testUser := map[string]interface{}{
			"telegram_id": 123456789,
			"username": "test_user",
			"first_name": "Test User",
		}
		
		jsonData, _ := json.Marshal(testUser)
		
		userURL := supabaseURL + "/rest/v1/users"
		userReq, _ := http.NewRequest("POST", userURL, bytes.NewBuffer(jsonData))
		userReq.Header.Set("Authorization", "Bearer "+serviceKey)
		userReq.Header.Set("apikey", serviceKey)
		userReq.Header.Set("Content-Type", "application/json")
		userReq.Header.Set("Prefer", "return=representation")
		
		userResp, err := client.Do(userReq)
		if err != nil {
			fmt.Printf("❌ Failed to create user: %v\n", err)
			return
		}
		defer userResp.Body.Close()
		
		userBody, _ := io.ReadAll(userResp.Body)
		
		if userResp.StatusCode == 201 || userResp.StatusCode == 409 {
			fmt.Println("✅ Database table access successful!")
			fmt.Printf("Response: %s\n", string(userBody))
		} else {
			fmt.Printf("❌ Database access failed: %d - %s\n", userResp.StatusCode, string(userBody))
		}
		
	} else {
		fmt.Printf("❌ Connection failed: %d - %s\n", resp.StatusCode, string(body))
	}
}