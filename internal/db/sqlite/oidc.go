package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/gabehf/koito/internal/models"
)

func (s *Sqlite) GetUserByOidcSubject(ctx context.Context, issuer, subject string) (*models.User, error) {
	var u models.User
	var role string
	err := s.db.QueryRowContext(ctx, `
		SELECT u.id, u.username, u.role, u.password
		FROM users u
		JOIN oidc_links ol ON u.id = ol.user_id
		WHERE ol.issuer = ? AND ol.subject = ?
		LIMIT 1`,
		issuer, subject,
	).Scan(&u.ID, &u.Username, &role, &u.Password)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("GetUserByOidcSubject: %w", err)
	}
	u.Role = models.UserRole(role)
	return &u, nil
}

func (s *Sqlite) GetOidcLinksByUserID(ctx context.Context, userID int32) ([]models.OidcLink, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, user_id, issuer, subject, created_at
		FROM oidc_links
		WHERE user_id = ?
		ORDER BY created_at ASC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("GetOidcLinksByUserID: %w", err)
	}
	defer rows.Close()

	links := make([]models.OidcLink, 0)
	for rows.Next() {
		var link models.OidcLink
		var createdAt int64
		if err := rows.Scan(&link.ID, &link.UserID, &link.Issuer, &link.Subject, &createdAt); err != nil {
			return nil, fmt.Errorf("GetOidcLinksByUserID: scan: %w", err)
		}
		link.CreatedAt = time.Unix(createdAt, 0).UTC()
		links = append(links, link)
	}
	return links, rows.Err()
}

func (s *Sqlite) SaveOidcLink(ctx context.Context, userID int32, issuer, subject string) (*models.OidcLink, error) {
	if issuer == "" || subject == "" {
		return nil, errors.New("SaveOidcLink: issuer and subject are required")
	}
	now := time.Now().Unix()
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO oidc_links (user_id, issuer, subject, created_at)
		VALUES (?, ?, ?, ?)`,
		userID, issuer, subject, now,
	)
	if err != nil {
		return nil, fmt.Errorf("SaveOidcLink: %w", err)
	}
	id64, _ := res.LastInsertId()
	return &models.OidcLink{
		ID:        int32(id64),
		UserID:    userID,
		Issuer:    issuer,
		Subject:   subject,
		CreatedAt: time.Unix(now, 0).UTC(),
	}, nil
}

func (s *Sqlite) DeleteOidcLink(ctx context.Context, userID int32, id int32) error {
	_, err := s.db.ExecContext(ctx,
		`DELETE FROM oidc_links WHERE id = ? AND user_id = ?`,
		id, userID,
	)
	if err != nil {
		return fmt.Errorf("DeleteOidcLink: %w", err)
	}
	return nil
}
