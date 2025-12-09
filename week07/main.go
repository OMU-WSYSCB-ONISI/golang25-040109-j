package main

import (
	"fmt"
	"html/template"
	"log" // 追加
	"net/http"
	"strconv"
)

func main() {
	// Week 07: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 07 課題")

	// 以下に実装してください
	http.HandleFunc("/", calcHandler)
	fmt.Println("サーバーが起動しました: http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server failed: ", err)
	}
}
func calcHandler(w http.ResponseWriter, r *http.Request) {
	var tpl = template.Must(template.New("calc").Parse(`
		<!DOCTYPE html>
		<html>
		<body>
			<h2>簡易計算機 [乗除追加] (Week 07)</h2>
			<form method="POST">
				数値1: <input type="number" name="num1" value="{{.Num1}}" required><br>
				数値2: <input type="number" name="num2" value="{{.Num2}}" required><br>
				演算:
				<label><input type="radio" name="op" value="add" checked> ＋</label>
				<label><input type="radio" name="op" value="sub"> －</label>
				<label><input type="radio" name="op" value="mul"> ×</label>
				<label><input type="radio" name="op" value="div"> ÷</label>
				<br>
				<input type="submit" value="計算">
			</form>
			{{if .Result}}
				<hr>
				<h3>結果: {{.Result}}</h3>
			{{end}}
		</body>
		</html>
	`))

	data := struct {
		Num1   string
		Num2   string
		Result string
	}{}

	if r.Method == http.MethodPost {
		n1Str := r.FormValue("num1")
		n2Str := r.FormValue("num2")
		op := r.FormValue("op")

		n1, _ := strconv.Atoi(n1Str)
		n2, _ := strconv.Atoi(n2Str)

		var res string
		switch op {
		case "add":
			res = fmt.Sprintf("%d", n1+n2)
		case "sub":
			res = fmt.Sprintf("%d", n1-n2)
		case "mul":
			res = fmt.Sprintf("%d", n1*n2)
		case "div":
			if n2 != 0 {
				res = fmt.Sprintf("%.2f", float64(n1)/float64(n2))
			} else {
				res = "エラー (0で割れません)"
			}
		}

		data.Num1 = n1Str
		data.Num2 = n2Str
		data.Result = res
	}
	if err := tpl.Execute(w, data); err != nil {
		log.Println("Template execute error: ", err)
	}
}
