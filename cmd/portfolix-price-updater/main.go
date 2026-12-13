package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/S4kur4/Portfolix/internal/analytics"
	"github.com/S4kur4/Portfolix/internal/core"
	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/S4kur4/Portfolix/internal/market"
	"github.com/S4kur4/Portfolix/internal/storage"
)

func main() {
	once := flag.Bool("once", false, "run a single quote update pass and exit")
	flag.Parse()

	dbPath := core.DefaultDatabasePath("app.portfolix.mac")
	repo, err := storage.Open(dbPath)
	if err != nil {
		log.Fatalf("price-updater: open db: %v", err)
	}
	defer repo.Close()

	adapter := market.NewAdapter()

	if *once {
		runPass(context.Background(), repo, adapter)
		return
	}

	for {
		enabledStr, _, _ := repo.GetSetting(core.AutoUpdateEnabledSettingKey)
		if enabledStr == "false" {
			time.Sleep(5 * time.Minute)
			continue
		}
		freq, ok, _ := repo.GetSetting(core.AutoUpdateFrequencySettingKey)
		if !ok || freq == "" {
			freq = "4 小时"
		}
		dailyMin := 9 * 60
		if dmStr, ok, _ := repo.GetSetting(core.AutoUpdateDailyTimeSettingKey); ok {
			if n, err := strconv.Atoi(dmStr); err == nil {
				dailyMin = n
			}
		}
		var anchor, lastRun, lastAttempt *time.Time
		if s, ok, _ := repo.GetSetting(core.AutoUpdateScheduleAnchorKey); ok {
			if t, err := time.Parse(time.RFC3339, s); err == nil {
				anchor = &t
			}
		}
		if s, ok, _ := repo.GetSetting(core.AutoUpdateLastRunSettingKey); ok {
			if t, err := time.Parse(time.RFC3339, s); err == nil {
				lastRun = &t
			}
		}
		if s, ok, _ := repo.GetSetting(core.AutoUpdateLastAttemptSettingKey); ok {
			if t, err := time.Parse(time.RFC3339, s); err == nil {
				lastAttempt = &t
			}
		}

		delay := core.NextPriceUpdateDelaySeconds(freq, dailyMin, anchor, lastRun, lastAttempt, time.Now(), time.Local)
		if delay > 0 {
			sleepSec := min(delay, 60)
			time.Sleep(time.Duration(sleepSec) * time.Second)
			continue
		}

		claimed, err := repo.ClaimScheduledPriceUpdate(context.Background(), time.Now())
		if err != nil || !claimed {
			time.Sleep(30 * time.Second)
			continue
		}
		runPass(context.Background(), repo, adapter)
	}
}

func runPass(ctx context.Context, repo *storage.Repository, adapter *market.Adapter) {
	now := time.Now()
	positions, err := repo.LoadPositions()
	if err != nil {
		_ = repo.SetSetting(core.AutoUpdateLastErrorSettingKey, err.Error())
		return
	}

	updatedCount, failedCount := 0, 0
	var lastErr string
	for i := range positions {
		if !market.SupportsAutomaticQuote(positions[i]) {
			continue
		}
		callCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
		upd, err := adapter.RefreshPosition(callCtx, positions[i], now)
		cancel()
		if err != nil {
			failedCount++
			lastErr = fmt.Sprintf("%s: %v", positions[i].Symbol, err)
			continue
		}
		if saveErr := repo.UpsertPosition(upd, now); saveErr != nil {
			failedCount++
			lastErr = saveErr.Error()
			continue
		}
		positions[i] = upd
		updatedCount++
	}

	if updatedCount > 0 {
		trades, _ := repo.LoadTrades()
		closures, _ := repo.LoadClosures()
		sum := analytics.ComputePortfolioSummary(positions, trades, closures)
		_ = repo.SavePortfolioSnapshot(domain.PortfolioSnapshot{
			Date:           now.Format("2006-01-02"),
			TotalValueCNY:  sum.TotalValueCNY,
			TotalCostCNY:   sum.TotalCostCNY,
			TotalProfitCNY: sum.UnrealizedProfitCNY,
			ProfitRate:     sum.UnrealizedRatePct,
			UpdatedAt:      now.UTC().Format(time.RFC3339),
			CostKnown:      sum.CostKnown,
		})
	}

	nowISO := now.UTC().Format(time.RFC3339)
	_ = repo.SetSetting(core.AutoUpdateLastRunSettingKey, nowISO)
	_ = repo.SetSetting(core.AutoUpdateLastUpdatedCountKey, strconv.Itoa(updatedCount))
	_ = repo.SetSetting(core.AutoUpdateLastFailedCountKey, strconv.Itoa(failedCount))
	if failedCount == 0 {
		_ = repo.SetSetting(core.AutoUpdateLastSuccessSettingKey, nowISO)
		_ = repo.SetSetting(core.AutoUpdateLastResultSettingKey, "success")
		_ = repo.DeleteSetting(core.AutoUpdateLastErrorSettingKey)
	} else {
		_ = repo.SetSetting(core.AutoUpdateLastResultSettingKey, "partial")
		_ = repo.SetSetting(core.AutoUpdateLastErrorSettingKey, lastErr)
	}
	if os.Getenv("PORTFOLIX_UPDATER_VERBOSE") == "1" {
		log.Printf("price-updater: updated=%d failed=%d", updatedCount, failedCount)
	}
}
