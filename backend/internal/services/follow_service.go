package services

import (
	"database/sql"
	"log"
	"time"

	"backend/internal/models"

	"github.com/gofrs/uuid"
)

// FollowService manages follow relationships in SQLite database.
type FollowService struct {
	db *sql.DB
}

// NewFollowService creates a FollowService.
func NewFollowService(db *sql.DB) *FollowService {
	return &FollowService{
		db: db,
	}
}

// Follow creates a follow relationship. Idempotent.
func (s *FollowService) Follow(follower, following uuid.UUID) error {
	if follower == following {
		return nil
	}
	_, err := s.db.Exec(`
		INSERT OR IGNORE INTO follows (follower_id, following_id, created_at)
		VALUES (?, ?, datetime('now'))
	`, follower.String(), following.String())
	return err
}

// Unfollow removes a follow relationship. Idempotent.
func (s *FollowService) Unfollow(follower, following uuid.UUID) error {
	_, err := s.db.Exec(`
		DELETE FROM follows WHERE follower_id = ? AND following_id = ?
	`, follower.String(), following.String())
	return err
}

// IsFollowing returns true when follower follows following.
func (s *FollowService) IsFollowing(follower, following uuid.UUID) bool {
	var count int
	err := s.db.QueryRow(`
		SELECT COUNT(1) FROM follows WHERE follower_id = ? AND following_id = ?
	`, follower.String(), following.String()).Scan(&count)
	if err != nil {
		return false
	}
	return count > 0
}

// GetFollowers returns follower IDs for a given user.
func (s *FollowService) GetFollowers(user uuid.UUID) []uuid.UUID {
	rows, err := s.db.Query(`
		SELECT follower_id FROM follows WHERE following_id = ?
	`, user.String())
	if err != nil {
		log.Printf("GetFollowers query error: %v", err)
		return nil
	}
	defer rows.Close()

	var followers []uuid.UUID
	for rows.Next() {
		var idStr string
		if err := rows.Scan(&idStr); err == nil {
			if id, err := uuid.FromString(idStr); err == nil {
				followers = append(followers, id)
			}
		}
	}
	return followers
}

// GetFollowing returns IDs that the user is following.
func (s *FollowService) GetFollowing(user uuid.UUID) []uuid.UUID {
	rows, err := s.db.Query(`
		SELECT following_id FROM follows WHERE follower_id = ?
	`, user.String())
	if err != nil {
		log.Printf("GetFollowing query error: %v", err)
		return nil
	}
	defer rows.Close()

	var following []uuid.UUID
	for rows.Next() {
		var idStr string
		if err := rows.Scan(&idStr); err == nil {
			if id, err := uuid.FromString(idStr); err == nil {
				following = append(following, id)
			}
		}
	}
	return following
}

// IsPendingRequest checks if there is a pending follow request from follower to following.
func (s *FollowService) IsPendingRequest(follower, following uuid.UUID) bool {
	var count int
	err := s.db.QueryRow(`
		SELECT COUNT(1) FROM follow_requests WHERE follower_id = ? AND following_id = ? AND status = 'pending'
	`, follower.String(), following.String()).Scan(&count)
	if err != nil {
		return false
	}
	return count > 0
}

// CreateFollowRequest inserts a pending follow request.
func (s *FollowService) CreateFollowRequest(follower, following uuid.UUID) (uuid.UUID, error) {
	id := uuid.Must(uuid.NewV4())
	_, err := s.db.Exec(`
		INSERT OR IGNORE INTO follow_requests (id, follower_id, following_id, status, created_at, updated_at)
		VALUES (?, ?, ?, 'pending', datetime('now'), datetime('now'))
	`, id.String(), follower.String(), following.String())
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

// AcceptFollowRequest updates status to accepted and creates follow relationship in transaction.
func (s *FollowService) AcceptFollowRequest(follower, following uuid.UUID) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		UPDATE follow_requests SET status = 'accepted', updated_at = datetime('now')
		WHERE follower_id = ? AND following_id = ?
	`, follower.String(), following.String())
	if err != nil {
		return err
	}

	_, err = tx.Exec(`
		INSERT OR IGNORE INTO follows (follower_id, following_id, created_at)
		VALUES (?, ?, datetime('now'))
	`, follower.String(), following.String())
	if err != nil {
		return err
	}

	return tx.Commit()
}

// DeclineFollowRequest deletes the follow request.
func (s *FollowService) DeclineFollowRequest(follower, following uuid.UUID) error {
	_, err := s.db.Exec(`
		DELETE FROM follow_requests WHERE follower_id = ? AND following_id = ?
	`, follower.String(), following.String())
	return err
}

// CancelFollowRequest deletes the follow request.
func (s *FollowService) CancelFollowRequest(follower, following uuid.UUID) error {
	_, err := s.db.Exec(`
		DELETE FROM follow_requests WHERE follower_id = ? AND following_id = ?
	`, follower.String(), following.String())
	return err
}

// GetPendingFollowRequests returns all pending follow requests for a user (requests to follow them).
func (s *FollowService) GetPendingFollowRequests(user uuid.UUID) ([]models.FollowRequest, error) {
	rows, err := s.db.Query(`
		SELECT id, follower_id, following_id, status, created_at, updated_at
		FROM follow_requests
		WHERE following_id = ? AND status = 'pending'
		ORDER BY created_at DESC
	`, user.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reqs []models.FollowRequest
	for rows.Next() {
		var r models.FollowRequest
		var idStr, followerStr, followingStr, createdStr, updatedStr string
		if err := rows.Scan(&idStr, &followerStr, &followingStr, &r.Status, &createdStr, &updatedStr); err != nil {
			return nil, err
		}
		if id, err := uuid.FromString(idStr); err == nil {
			r.ID = id
		}
		if fid, err := uuid.FromString(followerStr); err == nil {
			r.FollowerID = fid
		}
		if fgid, err := uuid.FromString(followingStr); err == nil {
			r.FollowingID = fgid
		}
		// Try parsing time
		if t, err := time.Parse("2006-01-02 15:04:05", createdStr); err == nil {
			r.CreatedAt = t
		} else if t, err := time.Parse(time.RFC3339, createdStr); err == nil {
			r.CreatedAt = t
		}
		if t, err := time.Parse("2006-01-02 15:04:05", updatedStr); err == nil {
			r.UpdatedAt = t
		} else if t, err := time.Parse(time.RFC3339, updatedStr); err == nil {
			r.UpdatedAt = t
		}
		reqs = append(reqs, r)
	}
	return reqs, nil
}

