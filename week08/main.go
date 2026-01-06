package main

import (
	"fmt"
	"net/http"
	"runtime"
 	"strconv"
 	"strings"
)

func main() {
	// Week 08: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください
	fmt.Println("Week 08 課題")
	// 以下に実装してください
		fmt.Printf("Go version: %s\n", runtime.Version())
	http.Handle("/", http.FileServer(http.Dir("public/")))
		http.HandleFunc("/ave", avehandler)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func avehandler(w http.ResponseWriter, r *http.Request){
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	rpave := strings.ReplaceAll(r.FormValue("ave"), " ", "")
	spave := strings.Split(rpave, ",")
	dis := [11]float64{}
	sum := 0.0
	fmt.Println(spave)
	for i := range spave {
		tt, _ := strconv.ParseFloat(spave[i], 64)
		sum += tt
		dis[int(tt / 10)]++
	}
	fmt.Fprint(w, "平均は")
	fmt.Fprintln(w, sum / float64(len(spave)))
	fmt.Fprint(w, "10点刻みの分布は")
	for j:= range dis{
	if j < 10{
	fmt.Fprintln(w, j*10,"点から",j*10+9,"点：",dis[j])
	}else {
	fmt.Fprintln(w, "100点：", dis[j])
	}
	}
}
