package main

import (
  "fmt"
  "net/http"
)

func main() {
  http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hello From OpenShift S2I+startbuild!")
  })
  fmt.Println("Server running on port 8080")
  http.ListenAndServe(":8080", nil)
}
