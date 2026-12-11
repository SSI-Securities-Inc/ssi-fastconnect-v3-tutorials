/*
Sample 14 — Đặt rồi hủy nhiều lệnh trong 1 request (batch)
=============================================================
CẢNH BÁO: GỬI LỆNH THẬT. Mọi lệnh là LO MUA tại giá sàn (xa thị trường), phải gõ YES mới gửi.

Luồng:
 1. Lấy giá sàn SSI từ master data
 2. Dựng 3 lệnh LO mua, mỗi lệnh có ClientRequestID riêng (<= 20 ký tự)
 3. PlaceBatchOrders → đọc kết quả TỪNG lệnh
 4. CancelBatchOrders các lệnh vừa đặt thành công (theo OrderID)

Lưu ý:
  - Tối đa Config.MaxBatchOrders lệnh / batch (mặc định 20), SDK tự từ chối lô lớn hơn.
  - 1 lệnh sai có thể làm cả batch bị từ chối. SDK không tự retry.
  - ClientRequestID đã dùng trong ngày → DuplicateRequestError (HTTP 409); lệnh gốc có thể đang
    nằm trên sàn, kiểm tra sổ lệnh trước khi làm gì thêm.
  - Nếu dừng giữa chừng sau khi đã đặt, vào sổ lệnh hủy tay.
*/
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/auth"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/ssi"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/trading"
)

func main() {
	config, app := loadConfig()
	mustHave("private_key", app.PrivateKey) // lệnh được ký RSA, thiếu key thì không gửi được
	mustHave("equity_account", app.EquityAccount)
	a := ssi.NewAuth(config)
	defer a.Close()
	ensureAuth(a, app.OTP)
	t := ssi.NewTrading(a)
	// --- Bước 1: Giá sàn SSI từ master data (API phân trang toàn bộ mã nên hơi nặng) ---
	rows, err := ssi.NewData(a).MarketData.GetMasterData()
	if err != nil {
		log.Fatalf("Không lấy được master data: %v", err)
	}
	floor := 0.0
	for _, r := range rows {
		if r.Symbol == "SSI" {
			floor = r.Floor
		}
	}
	if floor <= 0 {
		log.Fatal("Không có giá sàn SSI, dừng để an toàn.")
	}
	fmt.Printf("Giá sàn SSI: %.0f\n", floor)
	if !confirmRealOrders(fmt.Sprintf("sẽ gửi 3 lệnh MUA THẬT SSI x 100 @ %.0f (giá sàn)", floor)) {
		return
	}
	// --- Bước 2: Dựng 3 lệnh LO mua ---
	tag := time.Now().Format("0102150405") // MMDDhhmmss
	items := make([]trading.BatchPlaceOrderItem, 0, 3)
	for i := 1; i <= 3; i++ {
		items = append(items, trading.BatchPlaceOrderItem{
			AccountNo:       app.EquityAccount,
			Symbol:          "SSI",
			Side:            trading.OrderSideBuy,
			Quantity:        100,
			Price:           floor,
			OrderType:       trading.OrderTypeLO,
			ClientRequestID: fmt.Sprintf("B%s%02d", tag, i), // <= 20 ký tự
		})
	}
	// --- Bước 3: Đặt batch ---
	fmt.Printf("\n--- PlaceBatchOrders (%s) ---\n", maskAccount(app.EquityAccount))
	res, err := t.Trading.PlaceBatchOrders(items)
	if err != nil {
		log.Fatalf("PlaceBatchOrders: %v", err)
	}
	fmt.Printf("Batch ID: %s\n", res.BatchRequestID)
	ok := 0
	var cancels []trading.BatchCancelOrderItem
	for _, r := range res.Results {
		if r.Success {
			ok++
			fmt.Printf("  OK   %s orderId=%s status=%s\n", r.ClientRequestID, r.OrderID, r.Status)
			if r.OrderID != "" {
				cancels = append(cancels, trading.BatchCancelOrderItem{AccountNo: app.EquityAccount, OrderID: r.OrderID}) // đúng 1 trong OrderID / ClientRequestID
			}
		} else {
			fmt.Printf("  FAIL %s code=%s msg=%s\n", r.ClientRequestID, r.ErrorCode, r.ErrorMessage)
		}
	}
	// --- Bước 4: Hủy batch các lệnh đặt thành công ---
	if len(cancels) > 0 {
		fmt.Println("\n--- CancelBatchOrders ---")
		cres, err := t.Trading.CancelBatchOrders(cancels)
		if err != nil {
			log.Fatalf("CancelBatchOrders: %v (vào sổ lệnh hủy tay)", err)
		}
		for _, r := range cres.Results {
			fmt.Printf("  success=%v orderId=%s status=%s %s\n", r.Success, r.OrderID, r.Status, r.ErrorCode)
		}
	}
	// --- Response Summary ---
	fmt.Println("\n[Response] placed_ok|placed_fail|cancel_requested")
	fmt.Printf("%d|%d|%d\n", ok, len(res.Results)-ok, len(cancels))
}

// confirmRealOrders in cảnh báo và chỉ cho đi tiếp khi người dùng gõ đúng YES.
func confirmRealOrders(what string) bool {
	fmt.Printf("\nCẢNH BÁO: %s.\nGõ YES để tiếp tục: ", what)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if strings.TrimSpace(line) != "YES" {
		fmt.Println("Đã hủy, không gửi lệnh nào.")
		return false
	}
	return true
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
