/*
Sample 21 — Tải file OHLC (Parquet) về đĩa
===========================================
Tải lịch sử OHLC dạng file Parquet về đĩa (khác GetOHLC* trả dữ liệu trong bộ nhớ).

Luồng:
 1. Xác thực (dữ liệu thị trường không cần OTP, như sample 03)
 2. Gọi hàm tải: SDK tự xin link rồi tải file về thư mục đích
 3. Nhận []market.OHLCFile: Path, kỳ phủ, SizeBytes, AlreadyExisted
 4. Gọi lại thì file có sẵn được dùng lại, không tải lại
 5. Tải toàn bộ lịch sử nến ngày

Lưu ý SDK 3.4.2:
  - Timeframe chỉ 1m / 15m (nến ngày dùng DownloadOHLCDailyHistory). Ngày dạng YYYY/MM/DD, không ở tương lai
    (giờ UTC+7), sai thì trả ValidationError. Không có dữ liệu thì trả danh sách rỗng.
  - File 1m phủ cả tuần Thứ Hai-CN, file 15m phủ cả tháng, file 1d là toàn bộ lịch sử. SDK không đọc Parquet,
    bạn tự lọc theo ngày. Tính năng này SDK ghi nhận là chưa kiểm với server thật.
  - Link tải do SDK tự xin và dùng nội bộ; sample không in link hay token.
*/
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/auth"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/market"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/ssi"
)

const symbol = "SSI"

// show in từng file: tên, kỳ phủ (nil với nến ngày), kích thước, đã có sẵn hay không.
func show(files []market.OHLCFile, err error) {
	if err != nil {
		log.Fatal(err)
	}
	if len(files) == 0 {
		fmt.Println("  Không có dữ liệu")
	}
	for _, f := range files {
		fmt.Printf("  %s | kỳ: %s..%s | %d bytes | AlreadyExisted=%v\n",
			filepath.Base(f.Path), day(f.PeriodStart), day(f.PeriodEnd), f.SizeBytes, f.AlreadyExisted)
	}
}

func day(t *time.Time) string {
	if t == nil {
		return "nil"
	}
	return t.Format("2006-01-02")
}

func main() {
	config, otp := loadConfig()

	auth := ssi.NewAuth(config)
	defer auth.Close()

	ensureAuth(auth, otp)

	svc := ssi.NewData(auth).MarketData
	ctx := context.Background()
	destDir := filepath.Join(os.TempDir(), "ssi_ohlc") // thư mục tạm của hệ điều hành, không tự xóa
	fmt.Printf("Thư mục lưu file: %s\n", destDir)

	// --- Bước 1: Nến 1 phút, một ngày (2025/12/01 là Thứ Hai, file phủ cả tuần) ---
	fmt.Printf("\n--- Nến 1 phút %s, ngày 2025/12/01 ---\n", symbol)
	show(svc.DownloadOHLCByDate(ctx, symbol, market.TimeframeMinute1, "2025/12/01", destDir))

	// --- Bước 2: Nến 15 phút, một ngày (file phủ cả tháng) ---
	fmt.Printf("\n--- Nến 15 phút %s, ngày 2025/11/20 ---\n", symbol)
	show(svc.DownloadOHLCByDate(ctx, symbol, market.TimeframeMinute15, "2025/11/20", destDir))

	// --- Bước 3: Gọi lại bước 1: file có sẵn nên AlreadyExisted=true, không tải lại ---
	// Muốn tải mới thì thêm market.WithOverwrite(true).
	fmt.Println("\n--- Gọi lại nến 1 phút (không overwrite) ---")
	show(svc.DownloadOHLCByDate(ctx, symbol, market.TimeframeMinute1, "2025/12/01", destDir))

	// --- Bước 4: Toàn bộ lịch sử nến ngày (kỳ là nil, file tên <SYMBOL>.parquet) ---
	fmt.Printf("\n--- Lịch sử nến ngày %s ---\n", symbol)
	show(svc.DownloadOHLCDailyHistory(ctx, symbol, destDir))

	fmt.Println("\nSDK không đọc Parquet: tự đọc bằng thư viện Parquet nếu cần (không bắt buộc).")
}

type appConfig struct {
	ClientID   string `json:"client_id"`
	APIKey     string `json:"api_key"`
	APISecret  string `json:"api_secret"`
	PrivateKey string `json:"private_key"`
	OTP        string `json:"otp"`
}

func loadConfig() (*ssi.Config, string) {
	config := ssi.NewConfig("<CLIENT_ID>")
	config.APIKey = "<API_KEY>"
	config.APISecret = "<API_SECRET>"
	config.PrivateKey = "<PRIVATE_KEY_CONTENT>"
	otp := "<OTP>"

	for _, path := range []string{"../config.json", "config.json"} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var appCfg appConfig
		if err := json.Unmarshal(data, &appCfg); err == nil {
			for dst, v := range map[*string]string{&config.ClientID: appCfg.ClientID, &config.APIKey: appCfg.APIKey,
				&config.APISecret: appCfg.APISecret, &config.PrivateKey: appCfg.PrivateKey, &otp: appCfg.OTP} {
				if v != "" {
					*dst = v
				}
			}
			break
		}
	}
	return config, otp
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
		if json.Unmarshal(data, &token) == nil && token.AccessToken != "" {
			return &token
		}
	}
	return nil
}

func saveToken(token *auth.Token) {
	data, err := json.MarshalIndent(token, "", "  ")
	if err == nil {
		err = os.WriteFile(tokenCacheFile, data, 0600)
	}
	if err != nil {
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
