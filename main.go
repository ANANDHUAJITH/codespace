
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Item struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

var data_base = make(map[string]string)

func test(w http.ResponseWriter, r *http.Request) {
	fmt.Println(r.Method)
	fmt.Println(r.Body)
	fmt.Println(r.URL.Query())
	fmt.Println(r.URL.Path)
	fmt.Println(r.Header)
}

func health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "OK")
}

func data_log(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	switch r.Method {

	case "POST":

		var data Item

		err := json.NewDecoder(r.Body).Decode(&data)
		if err != nil {
			http.Error(w, "Invalid JSON", 400)
			return
		}

		data_base[data.Key] = data.Value

		json.NewEncoder(w).Encode(map[string]string{
			"status": "stored",
			"key":    data.Key,
		})

	case "GET":

		key := r.URL.Query().Get("key")

		value, exist := data_base[key]

		if !exist {
			http.Error(w, "Not in database", 404)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"key":   key,
			"value": value,
		})

	default:
		http.Error(w, "Method not allowed", 405)
	}
}

func main() {
	http.HandleFunc("/test", test)
	http.HandleFunc("/health", health)
	http.HandleFunc("/data", data_log)

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
