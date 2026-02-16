package auth

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"siteblocker/api"
	"strings"
)

type User struct {
	Id          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Token       string `json:"token"` // Added Token
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
	// Or maybe the response is just the user object directly, depending on the C# controller
}

// Login performs authentication against the API
func Login(email, password string) (*User, error) {
	url := api.Endpoints.AuthLogin
	// MATCHING C# LOGIC in BantayPustaApp.cs:
	// var loginData = new { username = email, password = password };
	payload := map[string]string{
		"username": email,
		"password": password,
	}

	jsonPayload, _ := json.Marshal(payload)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("login failed: %s", resp.Status)
	}

	// Response structure based on C# usage
	type LoginResponse struct {
		Token    string `json:"token"`
		UserName string `json:"userName"`
	}

	var result LoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if result.Token == "" {
		return nil, fmt.Errorf("login succeeded but no token received")
	}

	// EXTRACT USER ID FROM TOKEN (Matching C# ExtractUserIdFromToken)
	userId, err := extractUserIdFromToken(result.Token)
	if err != nil {
		return nil, fmt.Errorf("failed to extract user id: %v", err)
	}

	return &User{
		Id:          userId,
		Email:       email,
		DisplayName: result.UserName,
		Token:       result.Token,
	}, nil
}

// extractUserIdFromToken decodes the JWT and grabs the 'sub' claim
func extractUserIdFromToken(tokenString string) (string, error) {
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid token format")
	}

	payload := parts[1]
	// Fix padding if necessary
	if l := len(payload) % 4; l > 0 {
		payload += strings.Repeat("=", 4-l)
	}

	decodedBytes, err := base64.URLEncoding.DecodeString(payload)
	if err != nil {
		// Try standard encoding if URL encoding fails
		decodedBytes, err = base64.StdEncoding.DecodeString(payload)
		if err != nil {
			return "", err
		}
	}

	var claims map[string]interface{}
	if err := json.Unmarshal(decodedBytes, &claims); err != nil {
		return "", err
	}

	if sub, ok := claims["sub"].(string); ok {
		return sub, nil
	}

	return "", fmt.Errorf("sub claim not found in token")
}
