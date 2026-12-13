package core

import (
	"math"
	"time"
)

const (
	AutoUpdateEnabledSettingKey       = "automatic_price_updates_enabled"
	AutoUpdateFrequencySettingKey     = "automatic_price_update_frequency"
	AutoUpdateDailyTimeSettingKey     = "automatic_price_update_daily_time_minutes"
	AutoUpdateScheduleAnchorKey       = "automatic_price_update_schedule_anchor_at"
	AutoUpdateLastRunSettingKey       = "automatic_price_update_last_run_at"
	AutoUpdateLastAttemptSettingKey   = "automatic_price_update_last_attempt_at"
	AutoUpdateLastSuccessSettingKey   = "automatic_price_update_last_success_at"
	AutoUpdateLastResultSettingKey    = "automatic_price_update_last_result"
	AutoUpdateLastUpdatedCountKey     = "automatic_price_update_last_updated_count"
	AutoUpdateLastFailedCountKey      = "automatic_price_update_last_failed_count"
	AutoUpdateLastErrorSettingKey     = "automatic_price_update_last_error"
	AutoUpdateAttemptLeaseSeconds     = 2 * 60
	AutoUpdateCompleteNotificationKey = "app.portfolix.mac.automaticPriceUpdateDidComplete"
)

// QuoteFrequencies lists all 7 supported automatic price update frequencies in Portfolix v0.2.0.
var QuoteFrequencies = []string{
	"5 分钟",
	"15 分钟",
	"30 分钟",
	"1 小时",
	"4 小时",
	"8 小时",
	"每日",
}

// RecoveredAnchor resolves the scheduling reference timestamp.
func RecoveredAnchor(scheduleAnchor, lastRun *time.Time, now time.Time) time.Time {
	if scheduleAnchor != nil {
		return *scheduleAnchor
	}
	if lastRun != nil {
		return *lastRun
	}
	return now
}

func intervalSecondsForFrequency(frequency string) (int, bool) {
	switch frequency {
	case "5 分钟":
		return 5 * 60, true
	case "15 分钟":
		return 15 * 60, true
	case "30 分钟":
		return 30 * 60, true
	case "1 小时":
		return 60 * 60, true
	case "4 小时":
		return 4 * 60 * 60, true
	case "8 小时":
		return 8 * 60 * 60, true
	case "每日", "每日固定时间":
		return 0, false
	default:
		return 60 * 60, true
	}
}

func maxTime(a, b *time.Time, fallback time.Time) time.Time {
	switch {
	case a != nil && b != nil:
		if b.After(*a) {
			return *b
		}
		return *a
	case a != nil:
		return *a
	case b != nil:
		return *b
	default:
		return fallback
	}
}

// NextPriceUpdateDelaySeconds returns how many seconds until the next automatic price update should fire.
func NextPriceUpdateDelaySeconds(
	frequency string,
	dailyTimeMinutes int,
	scheduleAnchor *time.Time,
	lastRun *time.Time,
	lastAttempt *time.Time,
	now time.Time,
	loc *time.Location,
) int {
	if loc == nil {
		loc = time.Local
	}
	nowLocal := now.In(loc)

	var scheduledDelay int
	if interval, isInterval := intervalSecondsForFrequency(frequency); isInterval {
		ref := maxTime(scheduleAnchor, lastRun, nowLocal)
		due := ref.Add(time.Duration(interval) * time.Second)
		scheduledDelay = max(0, int(math.Ceil(due.Sub(nowLocal).Seconds())))
	} else {
		minutes := min(max(dailyTimeMinutes, 0), 23*60+59)
		ref := maxTime(scheduleAnchor, lastRun, nowLocal)
		startOfToday := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, loc)
		todayRun := startOfToday.Add(time.Duration(minutes) * time.Minute)

		if nowLocal.Before(todayRun) {
			scheduledDelay = max(0, int(math.Ceil(todayRun.Sub(nowLocal).Seconds())))
		} else if ref.Before(todayRun) {
			scheduledDelay = 0
		} else {
			tomorrow := startOfToday.AddDate(0, 0, 1)
			nextRun := tomorrow.Add(time.Duration(minutes) * time.Minute)
			scheduledDelay = max(0, int(math.Ceil(nextRun.Sub(nowLocal).Seconds())))
		}
	}

	if scheduledDelay != 0 || lastAttempt == nil {
		return scheduledDelay
	}
	if lastRun != nil && !lastAttempt.After(*lastRun) {
		return scheduledDelay
	}
	leaseEnd := lastAttempt.Add(time.Duration(AutoUpdateAttemptLeaseSeconds) * time.Second)
	return max(0, int(math.Ceil(leaseEnd.Sub(nowLocal).Seconds())))
}

// MergeDailyPriceTrend updates a rolling price sparkline array (at most maximumCount points), replacing today's point if previousFetchedAt is on the same calendar day.
func MergeDailyPriceTrend(existing []float64, latestPrice float64, previousFetchedAt *time.Time, fetchedAt time.Time, maximumCount int, loc *time.Location) []float64 {
	if maximumCount <= 0 {
		return []float64{}
	}
	if len(existing) == 0 {
		return []float64{latestPrice}
	}
	if loc == nil {
		loc = time.Local
	}
	trend := append([]float64(nil), existing...)
	if previousFetchedAt != nil {
		p := previousFetchedAt.In(loc)
		f := fetchedAt.In(loc)
		if p.Year() == f.Year() && p.Month() == f.Month() && p.Day() == f.Day() {
			trend[len(trend)-1] = latestPrice
			if len(trend) > maximumCount {
				return trend[len(trend)-maximumCount:]
			}
			return trend
		}
	}
	trend = append(trend, latestPrice)
	if len(trend) > maximumCount {
		return trend[len(trend)-maximumCount:]
	}
	return trend
}
