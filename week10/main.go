package main

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"log"
	"runtime"
	"time"
)

const saveFile = "public/memo.txt" // データファイルの保存先

func main() {
	// Week 10: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 10 課題")

	// 以下に実装してください
	fmt.Printf("Go version: %s\n", runtime.Version())
	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/memo", memo)
	http.HandleFunc("/mwrite", mwrite)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server failed: ", err)
	}

}
func hellohandler(w http.ResponseWriter, r *http.Request) {
	// Fprintfのエラーもチェック（_で無視でも良いが、ログに出すと丁寧）
	if _, err := fmt.Fprintf(w, "こんにちは from Codespace !"); err != nil {
		log.Println("Error writing response:", err)
	}
}

func memo(w http.ResponseWriter, r *http.Request) {
	// データファイルを開く
	text, err := os.ReadFile(saveFile)
	if err != nil {
		text = []byte("（まだ書き込みはありません）")
	}

	htmlText := html.EscapeString(string(text))

	// 機能追加: 掲示板風のデザイン、POSTメソッド対応
	s := `
<html>
<head><meta charset="UTF-8"></head>
<body>
    <h1>ひとこと掲示板 (機能追加版)</h1>
    <style>textarea { width:99%; height:200px; font-family: monospace; }</style>
    <form method="POST" action="/mwrite">
        <input type="text" name="message" placeholder="メッセージを入力" style="width:80%;" required>
        <input type="submit" value="送信" />
    </form>
    <h3>過去のログ</h3>
    <textarea readonly>` + htmlText + `</textarea>
</body>
</html>`
	if _, err := w.Write([]byte(s)); err != nil {
		log.Println("Response Write Error:", err)
	}
}

func mwrite(w http.ResponseWriter, r *http.Request) {
	// POSTメソッド以外は許可しない
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Form parse error", http.StatusBadRequest)
		return
	}

	// フォームの名前を 'message' に合わせました
	if len(r.Form["message"]) == 0 {
		// リダイレクト (StatusFound = 302)
		http.Redirect(w, r, "/memo", http.StatusFound)
		return
	}
	message := r.Form["message"][0]

	// 機能追加: 現在時刻を取得
	timestamp := time.Now().Format("2006/01/02 15:04:05")

	// 機能追加: 日時＋メッセージ＋改行 の形式にする
	logLine := fmt.Sprintf("[%s] %s\n", timestamp, message)

	// 機能追加: 上書き(WriteFile)ではなく、追記(OpenFile + Append)に変更
	f, err := os.OpenFile(saveFile, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		log.Println("File open error:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	defer f.Close()

	if _, err := f.WriteString(logLine); err != nil {
		log.Println("File write error:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	fmt.Println("saved: " + logLine)
	http.Redirect(w, r, "/memo", http.StatusSeeOther)
}
