package batchs

import (
	"context"
	"main/tools"
	"time"
)

var cancel context.CancelFunc

func Start() {
	var ctx context.Context
	ctx, cancel = context.WithCancel(context.Background())
	go cronBatch(ctx)
}

func cronBatch(ctx context.Context) {

	tools.Info("Batch actived")

	// Attend la prochaine heure des batchs
	if waitTheHour(ctx) {

		// Fréquence des batchs : défaut 24h
		period := tools.Cfg.Batch.HoursPeriod
		if period == 0 {
			period = 24
		}
		// Runner every 24 hours
		ticker := time.NewTicker(time.Duration(period) * time.Hour)
		defer ticker.Stop()

		// Iterate
		for {

			// The job
			runBatchs()

			// Wait
			select {
			// Next one
			case <-ticker.C:
				continue
				// Cancelled
			case <-ctx.Done():
				return
			}
		}
	}
}

func Stop() {
	// Ask the stop after current job if in progresss
	if cancel != nil {
		cancel()
	}
	tools.Info("Batch disactived")
}

func runBatchs() {

	tools.Info("Running batchs...")
	tools.Recover()

	// Pour chaque outil
	// Notifie, supprime ou desactive les users plus déclarés dans aucun projet
	deleteUsers()
}

func waitTheHour(ctx context.Context) bool {

	now := time.Now()

	// prochain instant (Défaut : minuit)
	next := time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		tools.Cfg.Batch.HourTime, 0, // Hour, minutes
		0, 0, // seconds, nano
		now.Location(),
	)
	// si est déjà passé aujourd'hui
	if !now.Before(next) {
		next = next.Add(24 * time.Hour)
	}
	// Attend cette heure
	select {
	case <-time.After(time.Until(next)):
		return true
	case <-ctx.Done():
		return false
	}
}
