package main

import (
	"fmt"
	"net/http"
)

func mainHandler(w http.ResponseWriter, r *http.Request) {
	//Не уверен, подразумевает ли задание данный ответ исключительно на корневой запрос, на всякий случай добавил проверку
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)

	_, err := w.Write([]byte("Hello from Effective Mobile!"))
	if err != nil {
		fmt.Println("write error:", err)
	}
}

func main() {
	http.HandleFunc("/", mainHandler)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Start server error:", err)
	}
}
