package main

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time" // 【追加】日時を扱うために必要
)

const (
	saveDir  = "public"
	fileName = "memo.txt"
)

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	// 【親切設計】保存用ディレクトリがなければ自動で作る
	if err := os.MkdirAll(saveDir, 0755); err != nil {
		fmt.Printf("ディレクトリ作成エラー: %v\n", err)
		return
	}

	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/memo", memo)
	http.HandleFunc("/mwrite", mwrite)

	fmt.Println("Launch server at http://localhost:8080/memo ...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

func memo(w http.ResponseWriter, r *http.Request) {
	saveFile := filepath.Join(saveDir, fileName)

	// データファイルを開く
	text, err := os.ReadFile(saveFile)
	if err != nil {
		// ファイルがないときは初期メッセージ
		text = []byte("ここにメモが表示されます。\n")
	}

	// HTMLのフォームを返す
	htmlText := html.EscapeString(string(text))

	s := `<html>
		<head><title>Go Memo</title></head>
		<body>
			<h3>一言メモ帳 (追記モード)</h3>
			<style>textarea { width:99%; height:300px; font-family: monospace; }</style>

			<form method='POST' action='/mwrite'>
				<input type='text' name='text' style="width: 80%;" placeholder="新しいメモを入力..." autofocus />
				<input type='submit' value='送信' />
			</form>

			<hr>
			<p>過去のログ:</p>
			<textarea readonly>` + htmlText + `</textarea>
		</body>
		</html>`
	w.Write([]byte(s))
}

func mwrite(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	if len(r.Form["text"]) == 0 {
		w.Write([]byte("フォームから投稿してください。"))
		return
	}
	text := r.Form["text"][0]

	//ただ保存するのではなく、日時をつけて整形する
	t := time.Now().Format("2006/01/02 15:04:05")
	logText := fmt.Sprintf("[%s] %s\n----------------\n", t, text)

	saveFile := filepath.Join(saveDir, fileName)

	f, err := os.OpenFile(saveFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("FILE ERROR:", err)
		return
	}
	defer f.Close()

	// ファイルに追記書き込み
	if _, err := f.WriteString(logText); err != nil {
		fmt.Println("WRITE ERROR:", err)
	}

	fmt.Println("save: " + text)

	http.Redirect(w, r, "/memo", http.StatusFound)
}
