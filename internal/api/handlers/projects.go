package handlers

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
)

type ProjectHandler struct {
	db *pgxpool.Pool
}

func NewProjectHandler(db *pgxpool.Pool) *ProjectHandler {
	return &ProjectHandler{db: db}
}

type projectSummary struct {
	ID             string     `json:"id"`
	OrganizationID string     `json:"organization_id"`
	Name           string     `json:"name"`
	CreatedAt      time.Time  `json:"created_at"`
	ArchivedAt     *time.Time `json:"archived_at,omitempty"`
	PublicKeyCount int64      `json:"public_key_count"`
	SessionCount   int64      `json:"session_count"`
	PageViewCount  int64      `json:"page_view_count"`
	LastUsedAt     *time.Time `json:"last_used_at,omitempty"`
	LastSessionAt  *time.Time `json:"last_session_at,omitempty"`
}

type projectScanner interface {
	Scan(dest ...any) error
}

func scanProject(row projectScanner) (projectSummary, error) {
	var project projectSummary
	var archivedAt, lastUsedAt, lastSessionAt sql.NullTime
	err := row.Scan(
		&project.ID,
		&project.OrganizationID,
		&project.Name,
		&project.CreatedAt,
		&archivedAt,
		&project.PublicKeyCount,
		&project.SessionCount,
		&project.PageViewCount,
		&lastUsedAt,
		&lastSessionAt,
	)
	if archivedAt.Valid {
		project.ArchivedAt = &archivedAt.Time
	}
	if lastUsedAt.Valid {
		project.LastUsedAt = &lastUsedAt.Time
	}
	if lastSessionAt.Valid {
		project.LastSessionAt = &lastSessionAt.Time
	}
	return project, err
}

const projectSummaryQuery = `
	SELECT p.id, p.organization_id, p.name, p.created_at, p.archived_at,
	       (SELECT COUNT(*) FROM api_keys k
	        WHERE k.project_id = p.id AND k.key_type = 'public' AND k.revoked_at IS NULL),
	       (SELECT COUNT(*) FROM sessions s WHERE s.project_id = p.id),
	       (SELECT COUNT(*) FROM page_views v WHERE v.project_id = p.id),
	       (SELECT MAX(k.last_used_at) FROM api_keys k
	        WHERE k.project_id = p.id AND k.key_type = 'public' AND k.revoked_at IS NULL),
	       (SELECT MAX(s.created_at) FROM sessions s WHERE s.project_id = p.id)
	FROM projects p
`

func (h *ProjectHandler) List(c *gin.Context) {
	rows, err := h.db.Query(c.Request.Context(),
		projectSummaryQuery+` WHERE p.organization_id = $1 ORDER BY p.created_at ASC`,
		middleware.GetOrgID(c),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "projects_failed", "message": err.Error()})
		return
	}
	defer rows.Close()

	projects := make([]projectSummary, 0)
	for rows.Next() {
		project, err := scanProject(rows)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "projects_failed", "message": err.Error()})
			return
		}
		projects = append(projects, project)
	}
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "projects_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"projects": projects, "count": len(projects)})
}

func (h *ProjectHandler) Get(c *gin.Context) {
	project, err := scanProject(h.db.QueryRow(c.Request.Context(),
		projectSummaryQuery+` WHERE p.organization_id = $1 AND p.id = $2`,
		middleware.GetOrgID(c), c.Param("id"),
	))
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "project_not_found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "project_lookup_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, project)
}

func (h *ProjectHandler) Create(c *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(req.Name) > 120 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_project_name", "message": "Project name must be between 1 and 120 characters."})
		return
	}

	project := projectSummary{
		ID:             "proj_" + uuid.NewString(),
		OrganizationID: middleware.GetOrgID(c),
		Name:           req.Name,
		CreatedAt:      time.Now().UTC(),
	}
	_, err := h.db.Exec(c.Request.Context(),
		`INSERT INTO projects (id, organization_id, name, created_at) VALUES ($1, $2, $3, $4)`,
		project.ID, project.OrganizationID, project.Name, project.CreatedAt,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "project_creation_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, project)
}

func (h *ProjectHandler) Update(c *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(req.Name) > 120 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_project_name", "message": "Project name must be between 1 and 120 characters."})
		return
	}

	tag, err := h.db.Exec(c.Request.Context(),
		`UPDATE projects SET name = $1 WHERE id = $2 AND organization_id = $3 AND archived_at IS NULL`,
		req.Name, c.Param("id"), middleware.GetOrgID(c),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "project_update_failed", "message": err.Error()})
		return
	}
	if tag.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "project_not_found"})
		return
	}
	h.Get(c)
}

func (h *ProjectHandler) Archive(c *gin.Context) {
	tx, err := h.db.Begin(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "project_archive_failed", "message": err.Error()})
		return
	}
	defer tx.Rollback(c.Request.Context())

	tag, err := tx.Exec(c.Request.Context(),
		`UPDATE projects SET archived_at = COALESCE(archived_at, NOW()) WHERE id = $1 AND organization_id = $2`,
		c.Param("id"), middleware.GetOrgID(c),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "project_archive_failed", "message": err.Error()})
		return
	}
	if tag.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "project_not_found"})
		return
	}
	if _, err := tx.Exec(c.Request.Context(),
		`UPDATE api_keys SET revoked_at = COALESCE(revoked_at, NOW()) WHERE project_id = $1 AND organization_id = $2`,
		c.Param("id"), middleware.GetOrgID(c),
	); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "project_key_revocation_failed", "message": err.Error()})
		return
	}
	if err := tx.Commit(c.Request.Context()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "project_archive_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"archived": true, "id": c.Param("id")})
}

func (h *ProjectHandler) Restore(c *gin.Context) {
	tag, err := h.db.Exec(c.Request.Context(),
		`UPDATE projects SET archived_at = NULL WHERE id = $1 AND organization_id = $2`,
		c.Param("id"), middleware.GetOrgID(c),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "project_restore_failed", "message": err.Error()})
		return
	}
	if tag.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "project_not_found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"restored": true, "id": c.Param("id")})
}

func (h *ProjectHandler) CurrentIntegration(c *gin.Context) {
	projectID := middleware.GetProjectID(c)
	if projectID == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "project_not_bound", "message": "This API key is not associated with a project."})
		return
	}
	var project struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := h.db.QueryRow(c.Request.Context(),
		`SELECT id, name FROM projects WHERE id = $1 AND organization_id = $2 AND archived_at IS NULL`,
		projectID, middleware.GetOrgID(c),
	).Scan(&project.ID, &project.Name); err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "project_not_found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "project_lookup_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, project)
}
