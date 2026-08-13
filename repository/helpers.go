package repository

import "time"

func todayStr() string {
	return time.Now().Format("2006-01-02")
}
