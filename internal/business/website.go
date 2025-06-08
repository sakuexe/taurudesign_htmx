package business

import (
	"log/slog"
	"time"
	// include timezone data in the build,
	// so that we dont need to rely on the container's
	// timezone data (non existent on scratch images)
	_ "time/tzdata" 
)

const (
	WebsiteUrl = "https://taurudesign.com"
	TimeFormat = "02.01.2006 15:04"
	TimeZone   = "Europe/Helsinki"
)

func ConvertToFinnishTime(t time.Time) time.Time {
	finland, err := time.LoadLocation(TimeZone)
	if err != nil {
		slog.Error("Could not load finnish timezone", "error", err.Error())
		return t
	}
	return t.In(finland)
}
