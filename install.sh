#!/usr/bin/env bash

set -eo pipefail

REPO_PATH=/home/$USER/Projects/zephyr-theme-patcher
#REPO_PATH=/home/$USER/zephyr-theme-patcher

BINARY_PATH=/home/$USER/.local/

if [[ $1 == "--zephyros-source-build" ]]; then
    echo "zephyros souce compilation mode enabled!"
    

    echo "[1/5] Updating Repo"
    git pull

    echo "[2/5] Copying files"
    mkdir build
    cp -r cmd build/
    cp -r lib build/
    cp -r templates build/
    cp go.mod build/
    cp main.go build/

    echo "[3/5] building from source"
    cd build
    go mod tidy
    go build -x -o zephyr-theme-patcher
    cd ../..

    echo "[4/5] copying all files to project root"
    cp -r build/zephyr-theme-patcher .

    echo "[5/5] cleaning cache"
    sudo rm -r build
    
else
    echo "[1/8] comming soon"
    false

fi