package main

import (
	"fmt"
	"net/http"
	"runtime"
 	"strconv"
	"math"
)

func main() {
	// Week 06: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 06 課題")

	// 以下に実装してください
	fmt.Printf("Go version: %s\n", runtime.Version())
		http.HandleFunc("/cal03", bmihandler)
	http.Handle("/", http.FileServer(http.Dir("public/")))
	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func bmihandler(w http.ResponseWriter, r *http.Request){
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	weight, _ := strconv.ParseFloat(r.FormValue("taiju"), 64)
	height, _ := strconv.ParseFloat(r.FormValue("shincho"), 64)
	fmt.Fprint(w, "BMIは")
	fmt.Fprintln(w, weight / math.Pow(height/100.0, 2))
}
