/*
Sample 23 — Topic filter dạng danh sách mã (stream.BuildTopic / stream.BuildTopics)
===================================================================================
Từ SDK 3.4.2, bộ lọc "a-b-c" là DANH SÁCH mã nối bằng "-" (không phải khoảng theo chữ cái).
BuildTopic dựng 1 topic, BuildTopics dựng mỗi mã 1 topic. Hàm thuần: không cần mạng, không cần config.
Quy tắc: tối đa 100 mã khác nhau mỗi topic, mỗi mã 1-64 ký tự chữ/số/_, mã được viết hoa, dấu phẩy bị từ chối.

Luồng:
 1. BuildTopic với danh sách mã nối bằng "-" (mã chữ thường được viết hoa)
 2. BuildTopics: mỗi mã một topic
 3. Rổ chỉ số với interval "*" (StreamIntervalAll)
 4. Dữ liệu sai bị chặn trước khi gửi (ValidationError)
*/
package main

import (
	"errors"
	"fmt"
	"log"

	ssisdk "github.com/SSI-Securities-Inc/ssi-sdk-go/v3"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/market"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/stream"
)

// must dừng chương trình nếu dựng topic lỗi (các ví dụ 1-3 đều hợp lệ).
func must(topic string, err error) string {
	if err != nil {
		log.Fatal(err)
	}
	return topic
}

func main() {
	tick := market.Timeframe("tick")

	// --- Bước 1: Một topic cho danh sách mã ---
	list := must(stream.BuildTopic("trade", "SSI-VND-HPG", tick))
	fmt.Println(list)                                                  // trade.SSI-VND-HPG@tick
	fmt.Println(must(stream.BuildTopic("trade", "ssi-vnd-hpg", tick))) // trade.SSI-VND-HPG@tick (viết hoa)

	// --- Bước 2: Mỗi mã một topic ---
	topics, err := stream.BuildTopics("quote", []string{"SSI", "VND", "HPG"}, "")
	if err != nil {
		log.Fatal(err)
	}
	for _, t := range topics {
		fmt.Println(t) // quote.SSI, quote.VND, quote.HPG
	}

	// --- Bước 3: Rổ chỉ số ---
	fmt.Println(must(stream.BuildTopic("trade", "VN30", stream.StreamIntervalAll))) // trade.VN30@*

	// --- Bước 4: Dữ liệu sai bị chặn trước khi gửi ---
	_, err = stream.BuildTopic("trade", "SSI,VND", tick) // dấu phẩy không hợp lệ
	var vErr *ssisdk.ValidationError
	if errors.As(err, &vErr) {
		fmt.Printf("ValidationError: %v\n", vErr)
	}

	// --- Response Summary ---
	fmt.Println("\n[Response] topic|topics_count")
	fmt.Printf("%s|%d\n", list, len(topics))
}
