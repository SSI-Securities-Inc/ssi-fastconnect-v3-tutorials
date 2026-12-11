/*
Sample 18 — Bắt lỗi SDK và đọc RetryAfterMs khi gọi API đọc
============================================================
Bắt đúng loại lỗi của SDK, đọc RetryAfterMs khi bị rate limit. Chỉ gọi API đọc (market data).

Luồng:
 1. Gọi một API đọc hợp lệ (master data)
 2. Gọi API đọc với tham số sai để thấy lỗi bị SDK chặn tại client
 3. Bắt lỗi bằng errors.As: lỗi con kiểm tra trước lỗi cha
 4. Chỉ in Message / Code / StatusCode, không in Headers, ResponseBody, config, token

Lưu ý:
  - SDK tự chờ Retry-After và thử lại GET tối đa 3 lần (<= 30 giây mỗi lần). RateLimitError tới
    được code bạn nghĩa là SDK đã bỏ cuộc: đọc RetryAfterMs, chờ rồi chạy lại.
  - Lệnh đặt/hủy không bao giờ được SDK tự retry. DuplicateRequestError (409, Unwrap về APIError):
    lệnh gốc có thể đang nằm trên sàn, tra sổ lệnh, đừng gửi lại.
  - ForbiddenError (403, Unwrap về AuthenticationError, cần SDK >= 3.4.2): token còn hạn nhưng
    thiếu scope, không cần OTP mới. Kiểm tra nó TRƯỚC AuthenticationError.
*/
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	ssisdk "github.com/SSI-Securities-Inc/ssi-sdk-go/v3"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/auth"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/market"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/ssi"
)

func main() {
	config, app := loadConfig()
	a := ssi.NewAuth(config)
	defer a.Close()
	ensureAuth(a, app.OTP)
	d := ssi.NewData(a)

	// --- Bước 1: Gọi API đọc hợp lệ ---
	masterCount, errType := 0, "none"
	master, err := d.MarketData.GetMasterData()
	if err == nil {
		masterCount = len(master)
		fmt.Printf("Master data: %d mã\n", masterCount)
		// --- Bước 2: language ngoài "vn"/"en" -> SDK từ chối tại client, chưa gửi request ---
		_, err = d.MarketData.GetCorporateActions(market.WithCorporateActionsLanguage("xx"))
	}

	// --- Bước 3: Bắt lỗi, lớp con trước lớp cha ---
	var rl *ssisdk.RateLimitError
	var vErr *ssisdk.ValidationError
	var forbidden *ssisdk.ForbiddenError
	var authErr *ssisdk.AuthenticationError
	var apiErr *ssisdk.APIError
	if err != nil {
		errType = fmt.Sprintf("%T", err)
	}
	switch {
	case err == nil:
	case errors.As(err, &rl):
		wait := "không rõ"
		if rl.RetryAfterMs != nil {
			wait = fmt.Sprint(*rl.RetryAfterMs)
		}
		fmt.Printf("Rate limit (HTTP 429): đợi %s ms rồi chạy lại\n", wait)
	case errors.As(err, &vErr):
		fmt.Printf("ValidationError (chưa gửi request): %s\n", vErr.Message)
	case errors.As(err, &forbidden): // Unwrap về AuthenticationError nên phải đứng trước nó
		fmt.Printf("403 thiếu quyền/scope (code=%s): %s; không cần OTP mới\n", forbidden.Code, forbidden.Message)
	case errors.As(err, &authErr):
		fmt.Printf("Lỗi xác thực (code=%s): %s\n", authErr.Code, authErr.Message)
	case errors.As(err, &apiErr):
		fmt.Printf("Server từ chối: code=%s status=%d: %s\n", apiErr.Code, apiErr.StatusCode, apiErr.Message)
	default:
		fmt.Printf("%s: %v\n", errType, err)
	}

	// --- Response Summary ---
	fmt.Println("\n[Response] master_count|error_type")
	fmt.Printf("%d|%s\n", masterCount, errType)
}

type appConfig struct {
	ClientID          string `json:"client_id"`
	APIKey            string `json:"api_key"`
	APISecret         string `json:"api_secret"`
	PrivateKey        string `json:"private_key"`
	OTP               string `json:"otp"`
	EquityAccount     string `json:"equity_account"`
	DerivativeAccount string `json:"derivative_account"`
	LogLevel          string `json:"log_level"`
}

// loadConfig đọc config.json và dừng ngay khi thiếu trường bắt buộc (không có giá trị mặc định).
func loadConfig() (*ssi.Config, *appConfig) {
	for _, path := range []string{"../config.json", "config.json"} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var app appConfig
		if err := json.Unmarshal(data, &app); err != nil {
			log.Fatalf("%s không phải JSON hợp lệ", path)
		}
		mustHave("client_id", app.ClientID)
		mustHave("api_key", app.APIKey)
		mustHave("api_secret", app.APISecret)

		config := ssi.NewConfig(app.ClientID)
		config.APIKey = app.APIKey
		config.APISecret = app.APISecret
		config.PrivateKey = app.PrivateKey
		if app.LogLevel != "" {
			config.LogLevel = app.LogLevel
		}
		return config, &app
	}
	log.Fatal("Không tìm thấy config.json (../config.json hoặc config.json). Xem ../config.example.json")
	return nil, nil
}

func mustHave(field, value string) {
	if value == "" || strings.HasPrefix(value, "YOUR_") {
		log.Fatalf("Thiếu cấu hình %q trong config.json", field)
	}
}

// ── Token cache helper ──────────────────────────────────────────────────────

const sharedTokenFile = "../shared_token.json"
const tokenCacheFile = "token_cache.json"

func loadToken() *auth.Token {
	for _, file := range []string{sharedTokenFile, tokenCacheFile} {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		var token auth.Token
		if err := json.Unmarshal(data, &token); err != nil {
			continue
		}
		if token.AccessToken != "" {
			return &token
		}
	}
	return nil
}

func saveToken(token *auth.Token) {
	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		log.Printf("Lỗi khi serialize token: %v", err)
		return
	}
	if err := os.WriteFile(tokenCacheFile, data, 0600); err != nil {
		log.Printf("Lỗi khi lưu token: %v", err)
		return
	}
	fmt.Printf("Token đã lưu vào %s\n", tokenCacheFile)
}

// ensureAuth dùng token cache nếu còn hạn, refresh nếu được, còn không thì đăng nhập bằng OTP.
func ensureAuth(a *ssi.Auth, otp string) {
	if token := loadToken(); token != nil {
		a.TokenManager.SetToken(token)

		if !a.TokenManager.IsTokenExpired() {
			fmt.Println("Token còn hạn, dùng token từ file.")
			return
		}

		if !a.TokenManager.IsRefreshTokenExpired() {
			fmt.Println("Access token hết hạn, đang refresh...")
			newToken, err := a.Refresh()
			if err != nil {
				log.Printf("Refresh thất bại (%v), đang authenticate lại...", err)
			} else {
				saveToken(newToken)
				fmt.Println("Refresh token thành công.")
				return
			}
		}
	}

	mustHave("otp", otp)
	fmt.Println("Không có token hợp lệ, đang authenticate...")
	newToken, err := a.Authenticate(otp)
	if err != nil {
		log.Fatalf("Authenticate thất bại: %v", err)
	}
	saveToken(newToken)
	fmt.Println("Authenticate thành công.")
}
