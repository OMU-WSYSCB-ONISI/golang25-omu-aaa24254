package main

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"time"
)

const saveFile = "public/memos.json"

// メモ1件の構造体
type Memo struct {
	ID    int
	Title string
	Body  string
	CTime int64
}

// メモ一覧（スライス）
var memos []Memo

func main() {
	// Week 10: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 10 課題")

	// 以下に実装してください

	loadMemos()
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/memo", memoList)
	http.HandleFunc("/new", newMemo)
	http.HandleFunc("/save", saveMemo)
	http.HandleFunc("/update", updateMemo)
	http.HandleFunc("/edit", editMemo) 

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}
func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

// メモ一覧表示
func memoList(w http.ResponseWriter, r *http.Request) {
	s := "<html><body>"
	s += "<h1>メモ一覧</h1>"
	s += "<a href='/new'>新規メモ作成</a><hr>"

	for _, m := range memos {
		s += "<h3>" + html.EscapeString(m.Title) + "</h3>"
		s += "<pre>" + html.EscapeString(m.Body) + "</pre>"
		s += fmt.Sprintf(
			"<a href='/edit?id=%d'>編集</a><hr>",
			m.ID,
		)
	}

	s += "</body></html>"
	w.Write([]byte(s))
}

// 新規メモ入力画面
func newMemo(w http.ResponseWriter, r *http.Request) {
	s := `<html><body>
	<h1>新規メモ</h1>
	<form method="post" action="/save">
	タイトル:<br>
	<input name="title"><br><br>
	本文:<br>
	<textarea name="body" rows="5" cols="40"></textarea><br><br>
	<input type="submit" value="保存">
	</form>
	</body></html>`
	w.Write([]byte(s))
}

// メモ保存処理
func saveMemo(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	memo := Memo{
		ID:    len(memos) + 1,
		Title: r.FormValue("title"),
		Body:  r.FormValue("body"),
		CTime: time.Now().Unix(),
	}

	memos = append(memos, memo)
	saveMemos()

	http.Redirect(w, r, "/memo", http.StatusSeeOther)
}

// 既存メモ編集画面
func editMemo(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.Write([]byte("不正なIDです"))
		return
	}

	for _, m := range memos {
		if m.ID == id {
			s := "<html><body>"
			s += "<h1>メモ編集</h1>"
			s += "<form method='post' action='/update'>"
			s += fmt.Sprintf("<input type='hidden' name='id' value='%d'>", m.ID)
			s += "タイトル:<br>"
			s += "<input name='title' value='" + html.EscapeString(m.Title) + "'><br><br>"
			s += "本文:<br>"
			s += "<textarea name='body' rows='5' cols='40'>" +
				html.EscapeString(m.Body) + "</textarea><br><br>"
			s += "<input type='submit' value='更新'>"
			s += "</form></body></html>"

			w.Write([]byte(s))
			return
		}
	}

	w.Write([]byte("メモが見つかりません"))
}

// 編集内容を保存（上書き）
func updateMemo(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		w.Write([]byte("不正なIDです"))
		return
	}

	for i := range memos {
		if memos[i].ID == id {
			memos[i].Title = r.FormValue("title")
			memos[i].Body = r.FormValue("body")
			saveMemos()
			http.Redirect(w, r, "/memo", http.StatusSeeOther)
			return
		}
	}

	w.Write([]byte("メモが見つかりません"))
}

// ファイルへ保存
func saveMemos() {
	data, _ := json.MarshalIndent(memos, "", "  ")
	os.WriteFile(saveFile, data, 0644)
}

// ファイルから読み込み
func loadMemos() {
	data, err := os.ReadFile(saveFile)
	if err != nil {
		return
	}
	json.Unmarshal(data, &memos)
}
