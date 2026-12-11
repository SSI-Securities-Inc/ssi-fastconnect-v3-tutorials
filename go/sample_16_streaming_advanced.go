/*
Sample 16 — Quản lý subscription trên một kết nối streaming
=============================================================
Theo dõi kết nối, subscribe cả sàn (board) và rổ chỉ số, xem server đang giữ topic nào, rồi hủy.
Chỉ NHẬN dữ liệu thị trường, không cần tài khoản. Sample chạy khoảng 30 giây rồi tự thoát.

Luồng:
 1. SetOnConnection / SetOnData đăng ký TRƯỚC khi Connect để không bỏ lỡ "connected"
 2. Connect, xem IsConnected / ReconnectCount / LastError
 3. SubscribeBoard (HNX) và SubscribeIndex (VN30)
 4. Lắng nghe 30 giây, chỉ đếm message
 5. ListSubscription: server đang giữ những topic nào
 6. UnsubscribeBoard rồi UnsubscribeAll

Lưu ý: board có thể tạo hàng nghìn message/giây nên chỉ đếm, không in từng message.
Callback chạy trên goroutine của SDK: giữ NGẮN.
*/
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"sync/atomic"

	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/auth"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/market"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/ssi"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/transport"
)

func main() {
	config, app := loadConfig()

	a := ssi.NewAuth(config)
	defer a.Close()
	ensureAuth(a, app.OTP)

	s := ssi.NewStream(a)
	defer s.Disconnect()

	// --- Bước 1: Đăng ký callback trước khi Connect ---
	var total atomic.Int64
	s.Streaming.SetOnConnection(func(e transport.ConnectionEvent) {
		line := fmt.Sprintf("  [CONN] state=%s | reconnect=%d", e.State, e.ReconnectCount)
		if e.Err != nil {
			line += fmt.Sprintf(" | lỗi: %v", e.Err)
		}
		fmt.Println(line)
	})
	s.Streaming.SetOnData(func(msg interface{}) { total.Add(1) })

	// --- Bước 2: Kết nối và xem trạng thái ---
	if err := s.Connect(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("IsConnected=%v | ReconnectCount=%d | LastError=%v\n",
		s.Streaming.IsConnected(), s.Streaming.ReconnectCount(), s.Streaming.LastError())

	// --- Bước 3: Subscribe cả sàn HNX và các mã thành phần VN30 ---
	boards := []market.Board{market.BoardHNX}
	check("SubscribeBoard", s.Streaming.SubscribeBoard(boards, nil))
	check("SubscribeIndex", s.Streaming.SubscribeIndex([]string{"VN30"}, nil))

	// --- Bước 4: Lắng nghe 30 giây ---
	fmt.Println("\nĐang lắng nghe 30 giây...")
	waitMs := 30 * 1000
	s.Streaming.Wait(&waitMs)
	fmt.Printf("Đã nhận %d message.\n", total.Load())

	// --- Bước 5: Server đang giữ những topic nào ---
	subs, err := s.Streaming.ListSubscription(5000)
	if err != nil {
		log.Fatalf("ListSubscription thất bại: %v", err)
	}
	fmt.Printf("\nListSubscription: data=%d topic, trading=%d topic\n", len(subs["data"]), len(subs["trading"]))
	fmt.Printf("  data: %s\n", strings.Join(subs["data"], ", "))

	// --- Bước 6: Hủy từng phần rồi hủy tất cả ---
	check("UnsubscribeBoard", s.Streaming.UnsubscribeBoard(boards)) // board nặng nhất: hủy trước
	removed, err := s.Streaming.UnsubscribeAll()
	if err != nil {
		log.Printf("UnsubscribeAll lỗi: %v", err)
	}
	fmt.Printf("UnsubscribeAll đã gỡ %d topic data.\n", len(removed["data"]))
}

func check(what string, err error) {
	if err != nil {
		log.Fatalf("%s thất bại: %v", what, err)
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
