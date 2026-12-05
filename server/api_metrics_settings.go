package server

import (
	"context"
	"net/http"
	"time"

	"github.com/bolgov0zero/linager/server/store"
)

// Bytes of one stored point with its index, as measured on a fresh table. They are used until the tables of the
// installation are big enough to tell their own.
const (
	rawRowBytes = 147
	aggRowBytes = 212
	// rows it takes before the size of a tier says something about the size of a row
	rowsToMeasure = 10_000
)

// partitionDays is how much longer than the retention a tier may be kept: whole partitions are dropped.
var partitionDays = map[store.Granularity]float64{store.Hourly: 1.0 / 24, store.Daily: 1, store.Weekly: 7, store.Monthly: 30}

type metricsTierView struct {
	ID string `json:"id"`
	// Bytes is what the tier takes now.
	Bytes int64 `json:"bytes"`
	// BytesPerDay is what a day of the tier takes for all the servers.
	BytesPerDay   int64   `json:"bytes_per_day"`
	PartitionDays float64 `json:"partition_days"`
}

type metricsDiskView struct {
	Total uint64 `json:"total"`
	Avail uint64 `json:"avail"`
}

// metricsSettingsView is what Settings, Metrics shows.
type metricsSettingsView struct {
	store.MetricsSettings
	Defaults store.MetricsSettings  `json:"defaults"`
	Limits   map[string]store.Limit `json:"limits"`
	Servers  int                    `json:"servers"`
	Tiers    []metricsTierView      `json:"tiers"`
	// Disk is null when the disk of the database cannot be measured (then there is no disk guard either).
	Disk  *metricsDiskView `json:"disk"`
	Guard store.GuardState `json:"guard"`
}

func (a *Admin) metricsView(ctx context.Context) (metricsSettingsView, error) {
	var v metricsSettingsView
	set, err := a.DB.MetricsSettings(ctx)
	if err != nil {
		return v, err
	}
	usage, err := a.DB.MetricsUsage(ctx)
	if err != nil {
		return v, err
	}
	servers, err := a.DB.ServerCount(ctx)
	if err != nil {
		return v, err
	}
	v = metricsSettingsView{MetricsSettings: set, Defaults: store.DefaultMetricsSettings(), Limits: store.RetentionLimits, Servers: servers, Guard: a.DB.GuardState(ctx)}
	for _, t := range store.Tiers {
		u := usage[t.Name]
		row := float64(aggRowBytes)
		if t.Name == "raw" {
			row = rawRowBytes
		}
		if u.Rows >= rowsToMeasure {
			// the counts of the planner lag behind, so a measure far from the usual is not believed
			row = min(max(float64(u.RowBytes)/float64(u.Rows), row*0.8), row*3)
		}
		perDay := float64(servers) * (24 * time.Hour).Seconds() / t.Step.Seconds() * row
		v.Tiers = append(v.Tiers, metricsTierView{ID: t.Name, Bytes: u.Bytes, BytesPerDay: int64(perDay), PartitionDays: partitionDays[t.Gran]})
	}
	if a.Disk != nil {
		if d, ok := a.Disk(); ok {
			v.Disk = &metricsDiskView{Total: d.Total, Avail: d.Avail}
		}
	}
	return v, nil
}

func (a *Admin) metricsSettingsGet(w http.ResponseWriter, r *http.Request, _ *store.User) {
	v, err := a.metricsView(r.Context())
	if err != nil {
		a.Log.Error("metrics settings", "err", err)
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// metricsSettingsPut stores the settings and applies them at once. A shorter retention deletes data for good, so it
// needs the word of the administrator (confirm).
func (a *Admin) metricsSettingsPut(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		store.MetricsSettings
		Confirm bool `json:"confirm"`
	}
	if !decode(w, r, &req) {
		return
	}
	if err := req.Validate(); err != nil {
		jsonErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	was, err := a.DB.MetricsSettings(r.Context())
	if err != nil {
		was = store.DefaultMetricsSettings() // stored values that are not valid are replaced
	}
	if req.Shortens(was) && !req.Confirm {
		jsonErr(w, http.StatusConflict, "confirmation required")
		return
	}
	if err := a.DB.SetMetricsSettings(r.Context(), req.MetricsSettings); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	a.audit(r, u, "metrics.retention", "system", "", "", "ok", map[string]any{"from": was, "to": req.MetricsSettings})
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 30*time.Second)
	defer cancel()
	(&Scheduler{DB: a.DB, Log: a.Log}).Maintain(ctx, time.Now())
	a.metricsSettingsGet(w, r, u)
}
