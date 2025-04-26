#!/usr/bin/env sh

TEMPLATE_MOD_TIME=$(find internal/templates -mindepth 1 -maxdepth 1 -type d | while read dir; do
    time=$(git log -1 --date=iso --format="%ad" -- "$dir" | sed "s/\s//g")
    name=$(basename "$dir")
    echo "$time $name"
  done)

# build the x86 version
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
go build \
  -ldflags "-w -s -X 'github.com/sakuexe/taurudesign/internal/files.RawModTimesList=$TEMPLATE_MOD_TIME'" \
  -o ./bin/website .

# build the arm version
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
go build \
  -ldflags "-w -s -X 'github.com/sakuexe/taurudesign/internal/files.RawModTimesList=${TEMPLATE_MOD_TIME}'" \
  -o ./bin/website-arm .
