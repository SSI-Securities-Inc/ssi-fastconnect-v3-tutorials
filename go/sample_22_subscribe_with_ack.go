/*
Sample 22 — Subscribe có ack (Trading WebSocket)
================================================
Subscribe thường chỉ gửi frame, không biết server nhận hay từ chối. SubscribeOrderEventsWithAck chờ
server báo lại (ack) và trả SubscribeAckResult. Sample chỉ subscribe sự kiện lệnh của 1 tài khoản,
KHÔNG đặt lệnh. Cần token có scope trading WebSocket (như sample 17); thiếu scope thì server từ chối.

Luồng:
 1. tradingws.TradingWS: mở kết nối (luôn Close khi xong)
 2. SubscribeOrderEventsWithAck(account): gửi subscribe và chờ ack
 3. In kết quả ack: Status, Subscribed, Partial, Rejected, Unparsed
 4. UnsubscribeAllEvents rồi Close (defer)
*/
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	ssisdk "github.com/SSI-Securities-Inc/ssi-sdk-go/v3"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/auth"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/ssi"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/tradingws"
)

func main() { os.Exit(run()) }

func run() int {
	config, app := loadConfig()
	mustHave("equity_account", app.EquityAccount)
	accountNo := app.EquityAccount

	a := ssi.NewAuth(config)
	defer a.Close()
	ensureAuth(a, app.OTP)

	ctx, stop := context.WithTimeout(context.Background(), 30*time.Second)
	defer stop()

	// --- Bước 1: Kết nối. Lỗi từ chối lúc bắt tay (thiếu scope...) trả về ở đây. ---
	ws, err := tradingws.TradingWS(ctx, a)
	if err != nil {
		reportError(err)
		return 1
	}
	defer ws.Close()
	fmt.Printf("Đã kết nối trading WebSocket. Tài khoản: %s\n", maskAccount(accountNo))

	// --- Bước 2: Subscribe sự kiện lệnh và chờ ack (timeout mặc định của client) ---
	res, err := ws.SubscribeOrderEventsWithAck(ctx, accountNo)
	if err != nil {
		reportError(err)
		return 1
	}
	defer ws.UnsubscribeAllEvents() // Bước 4: chạy trước ws.Close()

	// --- Bước 3: In kết quả ack (số đếm = -1 nghĩa là không đọc được) ---
	fmt.Printf("  status     : %s\n", res.Status)
	fmt.Printf("  subscribed : %d\n", res.Subscribed)
	fmt.Printf("  partial    : %v\n", res.Partial)
	for _, r := range res.Rejected {
		fmt.Printf("  rejected   : %s x %d\n", r.Category, r.Count)
	}
	fmt.Printf("  unparsed   : %v\n", res.Unparsed)
	if res.Partial || res.Unparsed {
		fmt.Println("  Cảnh báo: chỉ subscribe được một phần / kết quả chưa đầy đủ, kiểm tra lại.")
	}

	// --- Response Summary ---
	fmt.Println("\n[Response] status|subscribed|partial|unparsed")
	fmt.Printf("%s|%d|%v|%v\n", res.Status, res.Subscribed, res.Partial, res.Unparsed)
	return 0
}

// reportError chỉ in loại lỗi + status/code. Không in thông điệp server, frame hay topic (topic chứa số tài khoản).
func reportError(err error) {
	var wsErr *ssisdk.TradingWSError
	var connErr *ssisdk.WebSocketError
	var vErr *ssisdk.ValidationError
	switch {
	case errors.As(err, &wsErr):
		fmt.Printf("TradingWSError: status=%d code=%s (kiểm tra scope trading WS)\n", wsErr.Status, wsErr.ErrorCode)
	case errors.As(err, &vErr):
		fmt.Println("ValidationError: tham số không hợp lệ, chưa gửi gì.")
	case errors.As(err, &connErr), errors.Is(err, context.DeadlineExceeded):
		fmt.Println("WebSocketError: timeout chờ ack hoặc mất kết nối. Chưa rõ server đã nhận chưa, kiểm tra lại trước khi subscribe lại.")
	default:
		fmt.Printf("Lỗi: %T\n", err)
	}
}

type appConfig struct {
	ClientID      string `json:"client_id"`
	APIKey        string `json:"api_key"`
	APISecret     string `json:"api_secret"`
	PrivateKey    string `json:"private_key"`
	OTP           string `json:"otp"`
	EquityAccount string `json:"equity_account"`
	LogLevel      string `json:"log_level"`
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

// ensureAuth: dùng token cache nếu còn hạn, refresh nếu được, không thì đăng nhập bằng OTP.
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
