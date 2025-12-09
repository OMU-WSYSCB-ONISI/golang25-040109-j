package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	// Week 04: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 04 課題")

	// 以下に実装してください
	http.HandleFunc("/info", infoHandler)

	fmt.Println("サーバーを起動。 http://localhost:8080/info でアクセス可能。")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("サーバー起動エラー:", err)
	}
}

func infoHandler(w http.ResponseWriter, r *http.Request) {
	currentTime := time.Now().Format("2006年01月02日 15時04分05秒 (Mon)")

	userAgent := r.Header.Get("User-Agent")

	responseMessage := fmt.Sprintf("今の時刻は**%s**で、利用しているブラウザは**%s**、ですね", currentTime, userAgent)

	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, responseMessage)
}
