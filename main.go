package main

import (
	"embed"
	"zephyr-theme-patcher/cmd"
)

//go:embed all:templates
var templates embed.FS

func main() {
	cli.Execute(templates)
}