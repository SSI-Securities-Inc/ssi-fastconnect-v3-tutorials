/*
Sample 15 — Vị thế (T1/T2 mua & bán) và sức mua PPMMR
=======================================================
Chỉ ĐỌC dữ liệu, không gửi lệnh.

Luồng:
 1. GetEquityPositions: số lượng, bán được, KL chờ về T1/T2 (cả mua lẫn bán)
 2. GetEquityPPMMR: sức mua, tỷ lệ margin, tiền mua/bán T0/T1/T2
 3. GetDerivativePositions / GetDerivativePPMMR (nếu config.json có derivative_account)

Lưu ý:
  - T1/T2BuyQuantity, T1/T2SellQuantity là KHỐI LƯỢNG cổ phiếu chờ về; BuyT0/T1/T2,
    SellT0/T1/T2 của PPMMR là SỐ TIỀN (VND).
  - PurchasingPower thay cho PurchasePower (deprecated).
*/
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/auth"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/ssi"
)

func main() {
	config, app := loadConfig()
	mustHave("equity_account", app.EquityAccount)
	accountNo := app.EquityAccount

	a := ssi.NewAuth(config)
	defer a.Close()
	ensureAuth(a, app.OTP)

	t := ssi.NewTrading(a)

	// --- Bước 1: Vị thế cổ phiếu ---
	fmt.Printf("\n--- Vị thế cổ phiếu (%s) ---\n", maskAccount(accountNo))
	positions, err := t.Portfolio.GetEquityPositions(accountNo)
	if err != nil {
		log.Fatal(err)
	}
	for _, p := range positions {
		fmt.Printf("  %-8s SL=%d bán được=%d giá vốn=%.0f | mua T1/T2=%d/%d | bán T1/T2=%d/%d\n",
			p.Symbol, p.Quantity, p.SellableQuantity, p.CostPrice,
			p.T1BuyQuantity, p.T2BuyQuantity, p.T1SellQuantity, p.T2SellQuantity)
	}

	// --- Bước 2: PPMMR cổ phiếu ---
	fmt.Println("\n--- PPMMR cổ phiếu ---")
	ppmmr, err := t.Portfolio.GetEquityPPMMR(accountNo)
	if err != nil {
		log.Fatal(err)
	}
	if ppmmr != nil { // nil nếu server không trả phần Equity
		fmt.Printf("  Sức mua (PurchasingPower): %.0f | Tỷ lệ margin: %.2f\n", ppmmr.PurchasingPower, ppmmr.MarginRatio)
		fmt.Printf("  Tiền mua T0/T1/T2: %.0f / %.0f / %.0f\n", ppmmr.BuyT0, ppmmr.BuyT1, ppmmr.BuyT2)
		fmt.Printf("  Tiền bán T0/T1/T2: %.0f / %.0f / %.0f\n", ppmmr.SellT0, ppmmr.SellT1, ppmmr.SellT2)
	}

	// --- Bước 3: Phái sinh (tùy chọn) ---
	if app.DerivativeAccount != "" && !strings.HasPrefix(app.DerivativeAccount, "YOUR_") {
		fmt.Printf("\n--- Phái sinh (%s) ---\n", maskAccount(app.DerivativeAccount))
		all, err := t.Portfolio.GetDerivativePositions(app.DerivativeAccount)
		if err != nil {
			log.Fatal(err)
		}
		if all != nil {
			fmt.Printf("  Vị thế mở: %d | đóng: %d\n", len(all.OpenPositions), len(all.ClosedPositions))
			for _, p := range all.OpenPositions {
				fmt.Printf("  %s long=%d short=%d net=%d floating P/L=%.0f\n", p.Symbol, p.Long, p.Short, p.Net, p.FloatingPL)
			}
		}
		dp, err := t.Portfolio.GetDerivativePPMMR(app.DerivativeAccount)
		if err != nil {
			log.Fatal(err)
		}
		if dp != nil {
			fmt.Printf("  Số dư: %.0f | Tổng P/L: %.0f | Rút được: %.0f\n", dp.AccountBalance, dp.TotalPL, dp.Withdrawable)
		}
	} else {
		fmt.Println("\n(Bỏ qua phái sinh: config.json chưa có derivative_account)")
	}

	// --- Response Summary ---
	if ppmmr != nil {
		fmt.Println("\n[Response] equity_positions|purchasing_power|margin_ratio")
		fmt.Printf("%d|%.0f|%.2f\n", len(positions), ppmmr.PurchasingPower, ppmmr.MarginRatio)
	}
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

// maskAccount che số tài khoản khi in ra màn hình/log: giữ 2 ký tự đầu và 2 ký tự cuối.
func maskAccount(acc string) string {
	if len(acc) <= 4 {
		return "****"
	}
	return acc[:2] + strings.Repeat("*", len(acc)-4) + acc[len(acc)-2:]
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
