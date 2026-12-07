package handlers

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
)

type PageViewHandler struct {
	db *pgxpool.Pool
}

func NewPageViewHandler(db *pgxpool.Pool) *PageViewHandler {
	return &PageViewHandler{db: db}
}

func (h *PageViewHandler) Track(c *gin.Context) {
	projectID := middleware.GetProjectID(c)
	if middleware.GetKeyType(c) != "public" || projectID == "" {
		c.JSON(http.StatusForbidden, gin.H{"error": "project_public_key_required"})
		return
	}

	var req struct {
		Path           string `json:"path" binding:"required"`
		ReferrerOrigin string `json:"referrer_origin"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	if len(req.Path) > 512 || !strings.HasPrefix(req.Path, "/") || strings.ContainsAny(req.Path, "?#") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_page_path", "message": "Path must be a site-relative path without query or fragment data."})
		return
	}

	referrerOrigin := ""
	if req.ReferrerOrigin != "" {
		referrer, err := url.Parse(req.ReferrerOrigin)
		if err != nil || (referrer.Scheme != "http" && referrer.Scheme != "https") || referrer.Host == "" || referrer.User != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_referrer_origin"})
			return
		}
		referrerOrigin = strings.ToLower(referrer.Scheme + "://" + referrer.Host)
		if len(referrerOrigin) > 512 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_referrer_origin"})
			return
		}
	}

	var active bool
	if err := h.db.QueryRow(c.Request.Context(),
		`SELECT EXISTS(SELECT 1 FROM projects WHERE id = $1 AND organization_id = $2 AND archived_at IS NULL)`,
		projectID, middleware.GetOrgID(c),
	).Scan(&active); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "project_lookup_failed", "message": err.Error()})
		return
	}
	if !active {
		c.JSON(http.StatusForbidden, gin.H{"error": "project_inactive"})
		return
	}

	_, err := h.db.Exec(c.Request.Context(), `
		INSERT INTO page_views (id, organization_id, project_id, path, referrer_origin, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		"pv_"+uuid.NewString(), middleware.GetOrgID(c), projectID, req.Path, referrerOrigin, time.Now().UTC(),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "page_view_recording_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"accepted": true})
}

type pageViewCount struct {
	Path  string `json:"path"`
	Views int64  `json:"views"`
}

type pageViewDay struct {
	Date  string `json:"date"`
	Views int64  `json:"views"`
}

type pageViewReferrer struct {
	Origin string `json:"origin"`
	Views  int64  `json:"views"`
}

type PageViewAnalytics struct {
	PeriodDays   int                `json:"period_days"`
	PageViews    int64              `json:"page_views"`
	TopPages     []pageViewCount    `json:"top_pages"`
	Daily        []pageViewDay      `json:"daily"`
	TopReferrers []pageViewReferrer `json:"top_referrers"`
}

func (h *PageViewHandler) Analytics(c *gin.Context) {
	if middleware.GetKeyType(c) != "jwt" {
		c.JSON(http.StatusForbidden, gin.H{"error": "user_session_required"})
		return
	}

	days := 30
	if rawDays := c.Query("days"); rawDays != "" {
		parsed, err := strconv.Atoi(rawDays)
		if err != nil || parsed < 1 || parsed > 90 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_period", "message": "days must be between 1 and 90."})
			return
		}
		days = parsed
	}
	projectID, allowed := middleware.ResolveProjectScope(c, c.Query("project_id"))
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "project_key_mismatch"})
		return
	}
	if projectID != "" {
		var exists bool
		if err := h.db.QueryRow(c.Request.Context(),
			`SELECT EXISTS(SELECT 1 FROM projects WHERE id = $1 AND organization_id = $2)`,
			projectID, middleware.GetOrgID(c),
		).Scan(&exists); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "project_lookup_failed", "message": err.Error()})
			return
		}
		if !exists {
			c.JSON(http.StatusNotFound, gin.H{"error": "project_not_found"})
			return
		}
	}

	result := PageViewAnalytics{
		PeriodDays:   days,
		TopPages:     make([]pageViewCount, 0),
		Daily:        make([]pageViewDay, 0),
		TopReferrers: make([]pageViewReferrer, 0),
	}
	filter := `organization_id = $1 AND created_at >= NOW() - ($2 * INTERVAL '1 day') AND ($3 = '' OR project_id = $3)`
	if err := h.db.QueryRow(c.Request.Context(),
		`SELECT COUNT(*) FROM page_views WHERE `+filter,
		middleware.GetOrgID(c), days, projectID,
	).Scan(&result.PageViews); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "page_view_analytics_failed", "message": err.Error()})
		return
	}

	rows, err := h.db.Query(c.Request.Context(), `
		SELECT path, COUNT(*) AS views FROM page_views
		WHERE `+filter+`
		GROUP BY path ORDER BY views DESC, path ASC LIMIT 10`,
		middleware.GetOrgID(c), days, projectID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "page_view_analytics_failed", "message": err.Error()})
		return
	}
	for rows.Next() {
		var row pageViewCount
		if err := rows.Scan(&row.Path, &row.Views); err != nil {
			rows.Close()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "page_view_analytics_failed", "message": err.Error()})
			return
		}
		result.TopPages = append(result.TopPages, row)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "page_view_analytics_failed", "message": err.Error()})
		return
	}
	rows.Close()

	rows, err = h.db.Query(c.Request.Context(), `
		SELECT TO_CHAR(DATE_TRUNC('day', created_at), 'YYYY-MM-DD'), COUNT(*)
		FROM page_views WHERE `+filter+`
		GROUP BY DATE_TRUNC('day', created_at) ORDER BY DATE_TRUNC('day', created_at)`,
		middleware.GetOrgID(c), days, projectID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "page_view_analytics_failed", "message": err.Error()})
		return
	}
	for rows.Next() {
		var row pageViewDay
		if err := rows.Scan(&row.Date, &row.Views); err != nil {
			rows.Close()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "page_view_analytics_failed", "message": err.Error()})
			return
		}
		result.Daily = append(result.Daily, row)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "page_view_analytics_failed", "message": err.Error()})
		return
	}
	rows.Close()

	rows, err = h.db.Query(c.Request.Context(), `
		SELECT referrer_origin, COUNT(*) AS views FROM page_views
		WHERE `+filter+` AND referrer_origin <> ''
		GROUP BY referrer_origin ORDER BY views DESC, referrer_origin ASC LIMIT 10`,
		middleware.GetOrgID(c), days, projectID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "page_view_analytics_failed", "message": err.Error()})
		return
	}
	for rows.Next() {
		var row pageViewReferrer
		if err := rows.Scan(&row.Origin, &row.Views); err != nil {
			rows.Close()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "page_view_analytics_failed", "message": err.Error()})
			return
		}
		result.TopReferrers = append(result.TopReferrers, row)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "page_view_analytics_failed", "message": err.Error()})
		return
	}
	rows.Close()

	c.JSON(http.StatusOK, result)
}
