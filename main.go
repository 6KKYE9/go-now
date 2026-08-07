package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	args := os.Args[1:]
	showUTC := false
	for _, a := range args {
		if a == "-u" || a == "--utc" {
			showUTC = true
		} else if a == "-h" || a == "--help" {
			fmt.Println("go-now 打印当前时间")
			fmt.Println("用法: go-now [-u]")
			fmt.Println("  -u  用 UTC 而不是本地时区")
			return
		}
	}

	now := time.Now()
	if showUTC {
		now = now.UTC()
	}

	fmt.Println("本地:", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Println("UTC :", time.Now().UTC().Format("2006-01-02 15:04:05"))
	fmt.Println("Unix:", now.Unix())
	fmt.Println("UnixNano:", now.UnixNano())
	fmt.Println("RFC3339:", now.Format(time.RFC3339))
}
