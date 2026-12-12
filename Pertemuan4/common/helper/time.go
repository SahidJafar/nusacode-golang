package helper

import "time"

const timeServerLocation = "Asia/Jakarta"

func TimeNow() time.Time {
	loc, err := time.LoadLocation(timeServerLocation)
	if err != nil {
		return time.Now()
	}
	return time.Now().In(loc)
}

func TimeRfc3339() string {
	return TimeNow().Format(time.RFC3339)
}
