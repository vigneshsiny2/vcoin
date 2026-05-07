#!/bin/bash
SERVICES="api-gateway:8080 admin-service:8087 notification-service:8088 wallet-service:8089 binance-bridge:8085 hedge-engine:8084"

for s in $SERVICES; do
  NAME=${s%:*}
  PORT=${s#*:}
  echo "Setting up $NAME on port $PORT..."
  
  cd "/home/pixel-mobile/Documents/vcoins/$NAME"
  
  if [ ! -f "go.mod" ]; then
    go mod init $NAME
  fi
  
  # if go.sum doesn't exist, create an empty one so Docker COPY doesn't fail
  if [ ! -f "go.sum" ]; then
    touch go.sum
  fi
  
  mkdir -p cmd
  
  cat << GOEOF > cmd/main.go
package main

import (
"fmt"
"net/http"
"log"
)

func main() {
http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {

port := "$PORT"
fmt.Printf("Starting $NAME on port %s\\n", port)
if err := http.ListenAndServe(":"+port, nil); err != nil {
%v", err)
}
}
GOEOF
done
echo "Done"
