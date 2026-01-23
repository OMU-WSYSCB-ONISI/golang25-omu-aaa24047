package main

import(
"fmt"
"math/rand"
"net/http"
"time"
)

func main() {


	fmt.Println("Week 03 課題")
	http.HandleFunc("/webfortune", webfortunehandler)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}

}
func webfortunehandler(w http.ResponseWriter, r *http.Request){
var fortune string = "おみくじ"
seed := time.Now().UnixNano()
d := rand.New(rand.NewSource(seed))
var num float32 = d.Float32()
if(num < 0.33){
fortune = "大吉"
}else if(num>= 0.33 && num < 0.66) {
fortune ="中吉"
}else if(num>= 0.66) {
fortune ="小吉"
}
fmt.Fprintln(w, fortune)



}
