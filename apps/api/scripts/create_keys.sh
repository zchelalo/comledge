#!/bin/sh
set -eu

mkdir -p ./keys

if [ -f ./keys/private_access.pem ] && \
   [ -f ./keys/public_access.pem ] && \
   [ -f ./keys/private_refresh.pem ] && \
   [ -f ./keys/public_refresh.pem ]; then
  exit 0
fi

openssl genrsa -out ./keys/private_access.pem 2048
openssl rsa -in ./keys/private_access.pem -pubout -out ./keys/public_access.pem
openssl genrsa -out ./keys/private_refresh.pem 2048
openssl rsa -in ./keys/private_refresh.pem -pubout -out ./keys/public_refresh.pem
