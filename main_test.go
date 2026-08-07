package main

import (
	"testing"
	"time"
)

func TestNowNonZero(t *testing.T) {
	// 基本 sanity：现在的时间戳应该是正的且合理
	if time.Now().Unix() < 1000000000 {
		t.Error("时间戳小得离谱，时钟可能坏了")
	}
}

func TestFormat(t *testing.T) {
	// 固定一个时间验证格式串没写反
	tm := time.Date(2026, 8, 8, 12, 30, 0, 0, time.UTC)
	if tm.Format("2006-01-02 15:04:05") != "2026-08-08 12:30:00" {
		t.Error("时间格式串不对")
	}
}
