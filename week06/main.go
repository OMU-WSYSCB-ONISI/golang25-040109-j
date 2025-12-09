package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"log"
)

func main() {
	// Week 06: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 06 課題")

	// 以下に実装してください
	http.HandleFunc("/", bmiHandler)
	fmt.Println("サーバーが起動しました: http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
			log.Fatal("Server failed: ", err)
	}
}
func bmiHandler(w http.ResponseWriter, r *http.Request) {
	// HTMLテンプレート
	var tpl = template.Must(template.New("bmi").Parse(`
		<!DOCTYPE html>
		<html>
		<body>
			<h2>BMI計算 (Week 06)</h2>
			<form method="POST">
				身長(cm): <input type="number" name="height" required> (整数)<br>
				体重(kg): <input type="number" name="weight" required> (整数)<br>
				<input type="submit" value="送信">
			</form>
			{{if .BMI}}
				<hr>
				<h3>結果</h3>
				<p>身長: {{.Height}}cm, 体重: {{.Weight}}kg</p>
				<p><b>BMI値: {{.BMI}}</b></p>
			{{end}}
		</body>
		</html>
	`))

	data := struct {
		Height string
		Weight string
		BMI    string
	}{}

	if r.Method == http.MethodPost {
		// 入力値の取得
		hStr := r.FormValue("height")
		wStr := r.FormValue("weight")

		// 整数として変換
		h, _ := strconv.ParseFloat(hStr, 64)
		kg, _ := strconv.ParseFloat(wStr, 64)

		if h > 0 {
			// BMI = 体重(kg) / (身長(m) * 身長(m))
			// 入力はcmなので 100 で割って m にする
			m := h / 100.0
			bmiVal := kg / (m * m)

			data.Height = hStr
			data.Weight = wStr
			data.BMI = fmt.Sprintf("%.2f", bmiVal)
		}
	}
	if err := tpl.Execute(w, data); err != nil {
		log.Println("Template execute error: ", err)
	}
}
