/*
Sample 19 — Sự kiện doanh nghiệp (Corporate actions)
=====================================================
Xem cổ tức, cổ phiếu thưởng, quyền mua... của các mã. Chỉ ĐỌC dữ liệu, không đặt lệnh.

Luồng:
 1. GetCorporateActions(): sự kiện của HÔM NAY (theo ngày của máy bạn)
 2. GetCorporateActionsHistorical(from, to): sự kiện trong một khoảng ngày ở quá khứ
 3. Lọc theo mã (WithCorporateActionsSymbol) và ngôn ngữ (WithCorporateActionsLanguage "vn"/"en")

Lưu ý:
  - SDK tự lấy hết các trang, bạn không cần tự phân trang.
  - Mọi trường là chuỗi đúng như server gửi: ngày dạng YYYY/MM/DD, Ratio không được parse,
    trường server để trống là "".
  - Mỗi lần gọi Historical tối đa 5 ngày; quá thì SDK báo ValidationError ngay tại client:
    hãy chia nhỏ khoảng ngày.
*/
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/auth"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/market"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/ssi"
)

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

func loadConfig() (*ssi.Config, string, string) {
	config := ssi.NewConfig("<CLIENT_ID>")
	config.APIKey = "<API_KEY>"
	config.APISecret = "<API_SECRET>"
	config.PrivateKey = "<PRIVATE_KEY_CONTENT>"
	accountNo := "<ACCOUNT_NO>"
	otp := "<OTP>"

	for _, path := range []string{"../config.json", "config.json"} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var appCfg appConfig
		if err := json.Unmarshal(data, &appCfg); err == nil {
			if appCfg.ClientID != "" {
				config.ClientID = appCfg.ClientID
			}
			if appCfg.APIKey != "" {
				config.APIKey = appCfg.APIKey
			}
			if appCfg.APISecret != "" {
				config.APISecret = appCfg.APISecret
			}
			if appCfg.PrivateKey != "" {
				config.PrivateKey = appCfg.PrivateKey
			}
			if appCfg.EquityAccount != "" {
				accountNo = appCfg.EquityAccount
			}
			if appCfg.OTP != "" {
				otp = appCfg.OTP
			}
			break
		}
	}
	return config, accountNo, otp
}

const dateFmt = "2006/01/02"

func main() {
	config, _, otp := loadConfig()

	auth := ssi.NewAuth(config)
	defer auth.Close()

	ensureAuth(auth, otp)

	data := ssi.NewData(auth)

	// --- Bước 1: Sự kiện của hôm nay ---
	fmt.Println("--- Sự kiện doanh nghiệp hôm nay ---")
	todayActions, err := data.MarketData.GetCorporateActions()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Tổng số sự kiện: %d\n", len(todayActions))
	for _, a := range todayActions[:min(5, len(todayActions))] {
		fmt.Printf("  %s | GDKHQ: %s | Chốt: %s | Tỷ lệ: %s | %s\n", a.Symbol, orDash(a.ExrightDate), orDash(a.RecordDate), orDash(a.Ratio), a.EventTitle)
	}

	// --- Bước 2: Sự kiện trong 5 ngày gần nhất ---
	now := time.Now()
	fromDate := now.AddDate(0, 0, -4).Format(dateFmt)
	toDate := now.Format(dateFmt)
	fmt.Printf("\n--- Sự kiện từ %s đến %s ---\n", fromDate, toDate)
	rangeActions, err := data.MarketData.GetCorporateActionsHistorical(fromDate, toDate)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Tổng số sự kiện: %d\n", len(rangeActions))
	for _, a := range rangeActions[:min(5, len(rangeActions))] {
		fmt.Printf("  %s | GDKHQ: %s | Chốt: %s | Tỷ lệ: %s | %s\n", a.Symbol, orDash(a.ExrightDate), orDash(a.RecordDate), orDash(a.Ratio), a.EventTitle)
	}

	// --- Bước 3: Lọc theo mã, trả tiêu đề bằng tiếng Anh ---
	fmt.Println("\n--- Sự kiện của mã SSI (tiếng Anh) ---")
	ssiActions, err := data.MarketData.GetCorporateActionsHistorical(fromDate, toDate,
		market.WithCorporateActionsSymbol("SSI"),
		market.WithCorporateActionsLanguage("en"),
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Tổng số sự kiện: %d\n", len(ssiActions))
	for _, a := range ssiActions[:min(5, len(ssiActions))] {
		fmt.Printf("  %s | GDKHQ: %s | Chốt: %s | Tỷ lệ: %s | %s\n", a.Symbol, orDash(a.ExrightDate), orDash(a.RecordDate), orDash(a.Ratio), a.EventTitle)
	}

	// --- Response Summary ---
	fmt.Println("\n[Response] today_count|range_count|ssi_range_count")
	fmt.Printf("%d|%d|%d\n", len(todayActions), len(rangeActions), len(ssiActions))
}

// orDash in "-" cho trường server để trống.
func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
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

// cleanOTP bỏ qua OTP rỗng hoặc còn là placeholder (<OTP>, YOUR_OTP_CODE) để rơi sang luồng Smart OTP / nhập tay.
func cleanOTP(otp string) string {
	v := strings.TrimSpace(otp)
	if v == "" || (strings.HasPrefix(v, "<") && strings.HasSuffix(v, ">")) || strings.HasPrefix(strings.ToUpper(v), "YOUR_") {
		return ""
	}
	return v
}

func ensureAuth(a *ssi.Auth, otpInput string) {
	otp := cleanOTP(otpInput)
	token := loadToken()

	if token != nil {
		// Luôn set token từ cache vào manager trước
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

	fmt.Println("Không tìm thấy token hợp lệ, đang authenticate...")
	newToken, err := a.Authenticate(otp)
	if err != nil {
		log.Fatalf("Authenticate thất bại: %v", err)
	}
	saveToken(newToken)
	fmt.Println("Authenticate thành công.")
}
