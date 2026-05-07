#!/bin/bash
SERVICES="api-gateway:8080 admin-service:8087 notification-service:8088 wallet-service:8089 binance-bridge:8085 hedge-engine:8084"

for s in $SERVICES; do
  NAME=${s%:*}
  PORT=${s#*:}
  
  cd "/home/pixel-mobile/Documents/vcoins/$NAME"
  
  if [ ! -f "go.mod" ]; then
    echo "module $NAME" > go.mod
    echo "go 1.23" >> go.mod
  fi
  
done
echo "Done"
