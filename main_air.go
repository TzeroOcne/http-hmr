//go:build air
/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package main

import (
	"neenary.me/http-hmr/server"
)

func main() {
  server.Serve("public", "8080")
}
