package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/greet/", greet)
	http.HandleFunc("/show", task)
	fmt.Println("server is going to start on port 8080...")
	http.ListenAndServe(":8080", nil)
}

func task(w http.ResponseWriter, r *http.Request) {
	t := []string{
		"I am learning git",
		"I am learning golang",
		"I am learning docker",
	}
	for _, tasks := range t {
		fmt.Fprintln(w, tasks)
	}
}

func greet(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Path[len("/greet"):]
	fmt.Fprintf(w, "hello %s, glad you are practicing Go!", name)

}
