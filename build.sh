#!/bin/sh
set -eu
cd "$(dirname "$0")"
export CGO_ENABLED=0
go test ./...
for pair in windows/amd64 darwin/arm64 darwin/amd64 linux/amd64 linux/arm64; do
    os=${pair%/*}
    arch=${pair#*/}
    folder=lsbmt-miner-$os-$arch
    exe=lsbmt-miner
    if [ "$os" = windows ]; then exe=lsbmt-miner.exe; fi
    mkdir -p "build/$folder"
    GOOS="$os" GOARCH="$arch" go build -trimpath -buildvcs=false -ldflags="-s -w" -o "build/$folder/$exe" .
    cp README.md PROTOCOL.md LICENSE genesis.json network.json "build/$folder/"
    if [ "$os" = linux ]; then
        (cd build && COPYFILE_DISABLE=1 tar -czf "$folder.tar.gz" "$folder/$exe" "$folder/README.md" "$folder/PROTOCOL.md" "$folder/LICENSE" "$folder/genesis.json" "$folder/network.json")
    else
        (cd build && zip -q -X "$folder.zip" "$folder/$exe" "$folder/README.md" "$folder/PROTOCOL.md" "$folder/LICENSE" "$folder/genesis.json" "$folder/network.json")
    fi
done
