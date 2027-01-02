package shared

import "time"

func CurrentDate() string {
	now := time.Now()
	return now.Format("01/02/2006")
}
