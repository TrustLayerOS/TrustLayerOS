package handlers

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// HealthDeps wires dependency checks for readiness / status.
type HealthDeps struct {
	DB    *pgxpool.Pool
	Redis *redis.Client
	MLURL string
}

var (
	healthMu   sync.RWMutex
	healthDeps HealthDeps
)

// SetHealthDeps registers DB/Redis/ML for /ready and /status.
func SetHealthDeps(d HealthDeps) {
	healthMu.Lock()
	defer healthMu.Unlock()
	healthDeps = d
}

func getHealthDeps() HealthDeps {
	healthMu.RLock()
	defer healthMu.RUnlock()
	return healthDeps
}

// Health is a liveness probe: process is up. Does not check dependencies.
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "trustlayeros",
		"probe":   "liveness",
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}

// Ready is a readiness probe: refuse traffic if Postgres or Redis is down.
func Ready(c *gin.Context) {
	deps := getHealthDeps()
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	checks := gin.H{}
	ok := true

	if deps.DB == nil {
		checks["postgres"] = "unconfigured"
		ok = false
	} else if err := deps.DB.Ping(ctx); err != nil {
		checks["postgres"] = "down"
		ok = false
	} else {
		checks["postgres"] = "up"
	}

	if deps.Redis == nil {
		checks["redis"] = "unconfigured"
		ok = false
	} else if err := deps.Redis.Ping(ctx).Err(); err != nil {
		checks["redis"] = "down"
		ok = false
	} else {
		checks["redis"] = "up"
	}

	status := http.StatusOK
	state := "ready"
	if !ok {
		status = http.StatusServiceUnavailable
		state = "not_ready"
	}
	c.JSON(status, gin.H{
		"status":  state,
		"service": "trustlayeros",
		"probe":   "readiness",
		"checks":  checks,
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}

// Status returns a public-ish component map for operators / status pages.
func Status(c *gin.Context) {
	deps := getHealthDeps()
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	components := gin.H{
		"api": "operational",
	}

	if deps.DB != nil && deps.DB.Ping(ctx) == nil {
		components["postgres"] = "operational"
	} else {
		components["postgres"] = "degraded"
	}
	if deps.Redis != nil && deps.Redis.Ping(ctx).Err() == nil {
		components["redis"] = "operational"
	} else {
		components["redis"] = "degraded"
	}
	if deps.MLURL != "" {
		components["ml"] = "configured"
	} else {
		components["ml"] = "disabled"
	}

	overall := "operational"
	for _, v := range components {
		if s, _ := v.(string); s == "degraded" {
			overall = "degraded"
			break
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status":     overall,
		"service":    "trustlayeros",
		"components": components,
		"slo": gin.H{
			"target_uptime":           "99.5%",
			"p95_events_ingest_ms":    200,
			"p95_evaluate_no_media_ms": 500,
			"p95_evaluate_media_ms":   5000,
			"note":                    "Measure before promising; see docs/ops/slo.md",
		},
		"time": time.Now().UTC().Format(time.RFC3339),
	})
}
