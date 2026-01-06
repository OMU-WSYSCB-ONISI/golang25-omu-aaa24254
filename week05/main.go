package main

import (
	"fmt"
	"net/http"
	"runtime"
 	"strconv"
 	"strings"
	"math"
)

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())
		http.HandleFunc("/cal03", bmihandler)
	http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/hello", hellohandler)
        http.HandleFunc("/enq", enqhandler)
	http.HandleFunc("/fdump", fdump)
        http.HandleFunc("/cal00", cal00handler)
        http.HandleFunc("/cal01", calpmhandler)
        http.HandleFunc("/sum", sumhandler)
		http.HandleFunc("/cal02", cal02handler)
		http.HandleFunc("/ave", avehandler)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

func fdump(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	// フォームはマップとして利用でき以下で内容を確認できる．
	for k, v := range r.Form {
		fmt.Printf("%v : %v\n", k, v)
	}
}

func enqhandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	// r.FormValue("name")として，フォーム中name欄の値を得る
	fmt.Fprintln(w, r.FormValue("name")+"さん，ご協力ありがとうございます.\n年齢は"+r.FormValue("age")+"で，性別は"+r.FormValue("gend")+"で，出身地は"+r.FormValue("birthplace")+"ですね")
}

func cal00handler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	price, _ := strconv.Atoi(r.FormValue("price"))
	num, _ := strconv.Atoi(r.FormValue("num"))
	fmt.Fprint(w, "合計金額は ")
	fmt.Fprintln(w, price*num)
}

func calpmhandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	x, _ := strconv.Atoi(r.FormValue("x"))
	y, _ := strconv.Atoi(r.FormValue("y"))
	switch r.FormValue("cal0") {
	case "+":
		fmt.Fprintln(w, x+y)
	case "-":
		fmt.Fprintln(w, x-y)
	}
}

func sumhandler(w http.ResponseWriter, r *http.Request) {
	var sum, tt int
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	tokuten := strings.Split(r.FormValue("dd"), ",")
	fmt.Println(tokuten)
	for i := range tokuten {
		tt, _ = strconv.Atoi(tokuten[i])
		sum += tt
	}
	fmt.Fprintln(w, sum)
	fmt.Println(sum)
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

func cal02handler(w http.ResponseWriter, r *http.Request){
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	x, _ := strconv.Atoi(r.FormValue("nx"))
	y, _ := strconv.Atoi(r.FormValue("ny"))
	switch r.FormValue("op") {
	case "+":
		fmt.Fprintln(w, x+y)
	case "-":
		fmt.Fprintln(w, x-y)
	case "*":
		fmt.Fprintln(w, x*y)
	case "/":
		fmt.Fprintln(w, x/y)
	}
}

func avehandler(w http.ResponseWriter, r *http.Request){
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	rpave := strings.ReplaceAll(r.FormValue("ave"), " ", "")
	spave := strings.Split(rpave, ",")
	dis := [11]int{}
	sum := 0
	fmt.Println(spave)
	for i := range spave {
		tt, _ := strconv.Atoi(spave[i])
		sum += tt
		dis[tt / 10]++
	}
	fmt.Fprint(w, "平均は")
	fmt.Fprintln(w, sum / len(spave))
	fmt.Fprint(w, "10点刻みの分布は")
	for j:= range dis{
	if j < 10{
	fmt.Fprintln(w, j*10,"点から",j*10+9,"点：",dis[j])
	}else {
	fmt.Fprintln(w, "100点：", dis[j])
	}
	}
}
