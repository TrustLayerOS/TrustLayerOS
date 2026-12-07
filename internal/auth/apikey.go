package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	publicKeyPrefix = "tl_public_"
	secretKeyPrefix = "tl_secret_"
	keyByteLength   = 32
)

// APIKeyService manages API key generation and validation.
type APIKeyService struct {
	db *pgxpool.Pool
}

func NewAPIKeyService(db *pgxpool.Pool) *APIKeyService {
	return &APIKeyService{db: db}
}

// GenerateKeyPair creates a new public+secret key pair for a project.
func (s *APIKeyService) GenerateKeyPair(ctx context.Context, orgID, projectID, name string) (publicKey, secretKey string, err error) {
	publicRaw, err := generateRandomKey()
	if err != nil {
		return "", "", fmt.Errorf("generating public key: %w", err)
	}
	secretRaw, err := generateRandomKey()
	if err != nil {
		return "", "", fmt.Errorf("generating secret key: %w", err)
	}

	publicKey = publicKeyPrefix + publicRaw
	secretKey = secretKeyPrefix + secretRaw

	// Hash both keys before storing
	publicHash, err := bcrypt.GenerateFromPassword([]byte(publicKey), bcrypt.DefaultCost)
	if err != nil {
		return "", "", fmt.Errorf("hashing public key: %w", err)
	}
	secretHash, err := bcrypt.GenerateFromPassword([]byte(secretKey), bcrypt.DefaultCost)
	if err != nil {
		return "", "", fmt.Errorf("hashing secret key: %w", err)
	}

	now := time.Now().UTC()

	// Store public key
	_, err = s.db.Exec(ctx, `
		INSERT INTO api_keys (organization_id, project_id, name, key_hash, key_prefix, key_type, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		orgID, projectID, name+" (public)",
		string(publicHash), publicKey[:len(publicKeyPrefix)+8],
		"public", now,
	)
	if err != nil {
		return "", "", fmt.Errorf("storing public key: %w", err)
	}

	// Store secret key
	_, err = s.db.Exec(ctx, `
		INSERT INTO api_keys (organization_id, project_id, name, key_hash, key_prefix, key_type, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		orgID, projectID, name+" (secret)",
		string(secretHash), secretKey[:len(secretKeyPrefix)+8],
		"secret", now,
	)
	if err != nil {
		return "", "", fmt.Errorf("storing secret key: %w", err)
	}

	return publicKey, secretKey, nil
}

// ValidateKey checks an API key and returns the organization ID if valid.
func (s *APIKeyService) ValidateKey(ctx context.Context, key string) (orgID string, keyType string, err error) {
	orgID, keyType, _, err = s.ValidateKeyWithProject(ctx, key)
	return orgID, keyType, err
}

func (s *APIKeyService) ValidateKeyWithProject(ctx context.Context, key string) (orgID string, keyType string, projectID string, err error) {
	if key == "" {
		return "", "", "", fmt.Errorf("empty api key")
	}

	// Determine key type from prefix
	var expectedType string
	switch {
	case strings.HasPrefix(key, publicKeyPrefix):
		expectedType = "public"
	case strings.HasPrefix(key, secretKeyPrefix):
		expectedType = "secret"
	default:
		return "", "", "", fmt.Errorf("invalid key format")
	}

	// Derive the prefix used for lookup (first 18 chars of the key)
	prefix := ""
	if len(key) >= 18 {
		prefix = key[:18]
	}

	// Fetch candidate keys with matching prefix and type
	rows, err := s.db.Query(ctx, `
		SELECT organization_id, key_hash, key_type, COALESCE(project_id, '')
		FROM api_keys
		WHERE key_prefix = $1 AND key_type = $2 AND revoked_at IS NULL`,
		prefix, expectedType,
	)
	if err != nil {
		return "", "", "", fmt.Errorf("querying api keys: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var candidateOrgID, hash, kt, candidateProjectID string
		if err := rows.Scan(&candidateOrgID, &hash, &kt, &candidateProjectID); err != nil {
			continue
		}
		if bcrypt.CompareHashAndPassword([]byte(hash), []byte(key)) == nil {
			// Update last_used_at asynchronously (best effort)
			go func() {
				bgCtx := context.Background()
				_, _ = s.db.Exec(bgCtx,
					"UPDATE api_keys SET last_used_at = $1 WHERE key_hash = $2",
					time.Now().UTC(), hash,
				)
			}()
			return candidateOrgID, kt, candidateProjectID, nil
		}
	}

	return "", "", "", fmt.Errorf("invalid or revoked api key")
}

const (
	DefaultDemoPublic = "tl_public_demodemo12DEADBEEF00000001"
	DefaultDemoSecret = "tl_secret_demodemo12DEADBEEF00000001"
)

// EnsureDemoKeys inserts well-known development keys for the laptop / compose demo.
func (s *APIKeyService) EnsureDemoKeys(ctx context.Context, orgID, publicKey, secretKey string, dev bool) error {
	if !dev {
		return nil
	}
	if publicKey == "" {
		publicKey = DefaultDemoPublic
	}
	if secretKey == "" {
		secretKey = DefaultDemoSecret
	}
	now := time.Now().UTC()
	pairs := []struct {
		raw, name, kt string
	}{
		{publicKey, "demo public", "public"},
		{secretKey, "demo secret", "secret"},
	}
	for _, p := range pairs {
		prefix := p.raw
		if len(prefix) > 18 {
			prefix = prefix[:18]
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(p.raw), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		var exists bool
		if err := s.db.QueryRow(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM api_keys
				WHERE key_prefix = $1 AND key_type = $2 AND revoked_at IS NULL
			)`, prefix, p.kt).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		_, err = s.db.Exec(ctx, `
			INSERT INTO api_keys (organization_id, name, key_hash, key_prefix, key_type, created_at)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			orgID, p.name, string(hash), prefix, p.kt, now,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

// generateRandomKey produces a URL-safe random string.
func generateRandomKey() (string, error) {
	b := make([]byte, keyByteLength)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
