package services

import (
	"context"
	"database/sql"
	"time"

	"backend/internal/models"

	"github.com/gofrs/uuid"
)

// NotificationService manages notifications
type NotificationService struct {
	db *sql.DB
}

func NewNotificationService(db *sql.DB) *NotificationService { return &NotificationService{db: db} }

// Create inserts a new notification and returns its ID
func (s *NotificationService) Create(ctx context.Context, n models.Notification) (uuid.UUID, error) {
	if n.ID == uuid.Nil {
		n.ID = uuid.Must(uuid.NewV4())
	}
	if n.CreatedAt.IsZero() {
		n.CreatedAt = time.Now().UTC()
	}
	query := `INSERT INTO notifications (id, recipient_id, initiator_id, type, reference_id, message, is_read, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := s.db.ExecContext(ctx, query, n.ID.String(), n.RecipientID.String(), nullableUUIDString(n.InitiatorID), n.Type, n.ReferenceID, n.Message, boolToInt(n.IsRead), n.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return uuid.Nil, err
	}
	return n.ID, nil
}

// MarkRead marks a notification as read
func (s *NotificationService) MarkRead(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.ExecContext(ctx, `UPDATE notifications SET is_read = 1 WHERE id = ?`, id.String())
	return err
}

// MarkAllRead marks all notifications for a user as read
func (s *NotificationService) MarkAllRead(ctx context.Context, recipientID uuid.UUID) error {
	_, err := s.db.ExecContext(ctx, `UPDATE notifications SET is_read = 1 WHERE recipient_id = ? AND is_read = 0`, recipientID.String())
	return err
}

// ListForUser returns notifications for a recipient ordered by newest first
func (s *NotificationService) ListForUser(ctx context.Context, recipientID uuid.UUID, limit int) ([]models.Notification, error) {
	if limit <= 0 {
		limit = 50
	}
	query := `
		SELECT 
			n.id, n.recipient_id, n.initiator_id, n.type, n.reference_id, n.message, n.is_read, n.created_at,
			CASE 
				WHEN n.type = 'follow_request' THEN (
					SELECT COALESCE(
						(SELECT status FROM follow_requests WHERE id = n.reference_id),
						'declined'
					)
				)
				WHEN n.type IN ('group_invitation', 'group_join_request') THEN (
					SELECT COALESCE(
						(SELECT status FROM group_invitations WHERE id = n.reference_id),
						'declined'
					)
				)
				ELSE NULL
			END as action_status
		FROM notifications n
		WHERE n.recipient_id = ?
		ORDER BY n.created_at DESC
		LIMIT ?
	`
	rows, err := s.db.QueryContext(ctx, query, recipientID.String(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ret := make([]models.Notification, 0)
	for rows.Next() {
		var (
			idStr, recipientStr, ntype, createdAtStr string
			initiatorStr, referenceIDStr, messageStr sql.NullString
			isRead                                   bool
			actionStatus                             sql.NullString
		)
		if err := rows.Scan(&idStr, &recipientStr, &initiatorStr, &ntype, &referenceIDStr, &messageStr, &isRead, &createdAtStr, &actionStatus); err != nil {
			return nil, err
		}
		id, _ := uuid.FromString(idStr)
		recipient, _ := uuid.FromString(recipientStr)
		var initiator *uuid.UUID
		if initiatorStr.Valid && initiatorStr.String != "" {
			if uid, err := uuid.FromString(initiatorStr.String); err == nil {
				initiator = &uid
			}
		}
		createdAt, _ := time.Parse(time.RFC3339, createdAtStr)
		if createdAt.IsZero() {
			createdAt, _ = time.Parse("2006-01-02 15:04:05", createdAtStr)
		}

		var refID, msg string
		if referenceIDStr.Valid {
			refID = referenceIDStr.String
		}
		if messageStr.Valid {
			msg = messageStr.String
		}

		var actStatus string
		if actionStatus.Valid {
			actStatus = actionStatus.String
		}

		ret = append(ret, models.Notification{
			ID:           id,
			RecipientID:  recipient,
			InitiatorID:  initiator,
			Type:         ntype,
			ReferenceID:  refID,
			Message:      msg,
			IsRead:       isRead,
			CreatedAt:    createdAt,
			ActionStatus: actStatus,
		})
	}
	return ret, nil
}

func nullableUUIDString(u *uuid.UUID) interface{} {
	if u == nil {
		return nil
	}
	return u.String()
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// CountUnread returns the number of unread notifications for a user.
func (s *NotificationService) CountUnread(ctx context.Context, recipientID uuid.UUID) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM notifications WHERE recipient_id = ? AND is_read = 0`, recipientID.String()).Scan(&count)
	return count, err
}
