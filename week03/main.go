package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

var fortunes = []string{"大吉", "中吉", "吉", "小吉", "末吉", "凶", "大凶"}

// 以下に実装してください
func main() {
	// Week 03: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください
	fmt.Println("Week 03 課題")
	rand.Seed(time.Now().UnixNano())
	http.HandleFunc("/webfortune", omikujiHandler)

	fmt.Println("サーバーを起動。 http://localhost:8080/webfortune でアクセス可能")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println(("サーバー起動エラー"))
	}
}

func omikujiHandler(w http.ResponseWriter, r *http.Request) {
	randomIndex := rand.Intn(len(fortunes))
	result := fortunes[randomIndex]

	ResponseMessage := fmt.Sprintf("今の運勢は**%s**です！", result)

	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, ResponseMessage)
}
