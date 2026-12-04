package infras

import "time"

func wibLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

func NowWIB() time.Time {
	return time.Now().In(wibLocation())
}

func FormatWIB(t time.Time) string {
	return t.In(wibLocation()).Format("2006-01-02T15:04:05.000-07:00")
}
