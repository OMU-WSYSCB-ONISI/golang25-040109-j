package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func main() {
	// Week 08: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 08 課題")

	// 以下に実装してください
	http.HandleFunc("/", scoreHandler)
	fmt.Println("サーバーが起動しました: http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server failed: ", err)
	}

}
func scoreHandler(w http.ResponseWriter, r *http.Request) {
	var tpl = template.Must(template.New("score").Parse(`
		<!DOCTYPE html>
		<html>
		<body>
			<h2>平均と得点分布 (Week 08)</h2>
			<form method="POST">
				<p>得点をカンマ(,)区切りで入力してください (例: 80, 95, 42)</p>
				<textarea name="scores" rows="3" cols="50">{{.InputStr}}</textarea><br>
				<input type="submit" value="分析開始">
			</form>

			{{if .Count}}
				<hr>
				<h3>分析結果</h3>
				<p>入力件数: {{.Count}}件</p>
				<p><b>平均点: {{.Average}}点</b></p>

				<h4>10点ごとの分布</h4>
				<ul>
				{{range $i, $cnt := .Dist}}
					{{if eq $i 10}}
						<li>100点: {{$cnt}}人</li>
					{{else}}
						<li>{{$i}}0点台: {{$cnt}}人</li>
					{{end}}
				{{end}}
				</ul>
			{{end}}
		</body>
		</html>
	`))

	data := struct {
		InputStr string
		Count    int
		Average  string
		Dist     [11]int
	}{}

	if r.Method == http.MethodPost {
		raw := r.FormValue("scores")
		data.InputStr = raw

		raw = strings.ReplaceAll(raw, "，", ",")
		raw = strings.ReplaceAll(raw, " ", "")
		raw = strings.ReplaceAll(raw, "\n", ",")

		strList := strings.Split(raw, ",")

		var sum int
		var count int
		var dist [11]int

		for _, s := range strList {
			if s == "" { continue }
			score, err := strconv.Atoi(s)
			if err == nil && score >= 0 && score <= 100 {
				sum += score
				count++

				if score == 100 {
					dist[10]++
				} else {
					dist[score/10]++
				}
			}
		}

		if count > 0 {
			data.Count = count
			data.Average = fmt.Sprintf("%.2f", float64(sum)/float64(count))
			data.Dist = dist
		}
	}
	if err := tpl.Execute(w, data); err != nil {
		log.Println("Template execute error: ", err)
	}
}
