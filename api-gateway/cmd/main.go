package main

import (
"fmt"
"net/http"
"log"
)

func main() {
http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {

port := "8080"
fmt.Printf("Starting api-gateway on port %s\n", port)
if err := http.ListenAndServe(":"+port, nil); err != nil {
%v", err)
}
}
