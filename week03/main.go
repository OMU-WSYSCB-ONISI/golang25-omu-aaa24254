package main
import (
	"fmt"
	"net/http"
	"math/rand"
	"time"
)
func main() {
	// Week 03: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください
http.HandleFunc("/webfortune", webfortunehandler)
	http.ListenAndServe(":8080", nil)
	fmt.Println("Week 03 課題")
	// 以下に実装してください
}
func webfortunehandler(w http.ResponseWriter, r *http.Request) {
	seed := time.Now().UnixNano()
	d := rand.New(rand.NewSource(seed))
	fortune :=d.Int31n(4)
	omikuzi := [...]string {"大吉", "小吉", "吉", "凶"}

	fmt.Fprintln(w, "今の運勢は",omikuzi[fortune],"ですね")
}
