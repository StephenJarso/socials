package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"backend/internal/middleware"
	"backend/internal/services"
	"backend/internal/websocket"

	"github.com/gofrs/uuid"
)

// followRequestPayload is used to accept a target user id when not provided in the URL.
type followRequestPayload struct {
	TargetID uuid.UUID `json:"target_id"`
}

type updateProfileRequestPayload struct {
	FirstName     *string `json:"first_name"`
	LastName      *string `json:"last_name"`
	Nickname      *string `json:"nickname"`
	AvatarImageID *string `json:"avatar_image_id"`
	CoverImageID  *string `json:"cover_image_id"`
	AboutMe       *string `json:"about_me"`
	IsPublic      *bool   `json:"is_public"`
}

// FollowHandler returns an HTTP handler to follow a user.
func FollowHandler(db *sql.DB, svc *services.FollowService, hub *websocket.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actorStr := middleware.GetUserID(r)
		if actorStr == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		actorID, err := uuid.FromString(actorStr)
		if err != nil {
			http.Error(w, "invalid user id", http.StatusBadRequest)
			return
		}

		// Try path parameter, then query param, then body
		targetStr := r.PathValue("id")
		if targetStr == "" {
			targetStr = r.URL.Query().Get("id")
		}
		var targetID uuid.UUID
		if targetStr == "" {
			var p followRequestPayload
			if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
				http.Error(w, "missing target id", http.StatusBadRequest)
				return
			}
			if p.TargetID == uuid.Nil {
				http.Error(w, "missing target id", http.StatusBadRequest)
				return
			}
			targetID = p.TargetID
		} else {
			targetID, err = uuid.FromString(targetStr)
			if err != nil {
				http.Error(w, "invalid target id", http.StatusBadRequest)
				return
			}
		}

		if actorID == targetID {
			http.Error(w, "cannot follow yourself", http.StatusBadRequest)
			return
		}

		// Check target user privacy
		var isPublic int
		err = db.QueryRowContext(r.Context(), "SELECT is_public FROM users WHERE id = ?", targetID.String()).Scan(&isPublic)
		if err != nil {
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}

		// Fetch actor details for notification message
		var actorFirstName, actorLastName string
		var actorNickname *string
		_ = db.QueryRowContext(r.Context(), "SELECT first_name, last_name, nickname FROM users WHERE id = ?", actorID.String()).Scan(&actorFirstName, &actorLastName, &actorNickname)
		actorName := actorFirstName + " " + actorLastName
		if actorNickname != nil && *actorNickname != "" {
			actorName = *actorNickname
		}

		if isPublic == 1 {
			// Public profile: follow directly
			if err := svc.Follow(actorID, targetID); err != nil {
				http.Error(w, "failed to follow", http.StatusInternalServerError)
				return
			}

			// Send new follower notification
			notificationID := uuid.Must(uuid.NewV4()).String()
			notificationMsg := actorName + " started following you."
			_, _ = db.ExecContext(r.Context(), `
				INSERT INTO notifications (id, recipient_id, initiator_id, type, reference_id, message, is_read, created_at)
				VALUES (?, ?, ?, 'new_follower', ?, ?, 0, datetime('now'))
			`, notificationID, targetID.String(), actorID.String(), targetID.String(), notificationMsg)

			if hub != nil {
				wsMsg := websocket.WebSocketMessage{
					Type: "notification",
					Data: map[string]any{
						"id":           notificationID,
						"recipient_id": targetID.String(),
						"initiator_id": actorID.String(),
						"type":         "new_follower",
						"reference_id": targetID.String(),
						"message":      notificationMsg,
						"is_read":      false,
						"created_at":   time.Now().UTC().Format(time.RFC3339),
					},
				}
				if payload, err := json.Marshal(wsMsg); err == nil {
					hub.BroadcastToRoom(targetID, payload)
				}
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{"status": "following", "is_following": true, "is_requested": false})
			return
		} else {
			// Private profile: create follow request
			reqID, err := svc.CreateFollowRequest(actorID, targetID)
			if err != nil {
				http.Error(w, "failed to create follow request", http.StatusInternalServerError)
				return
			}

			// Send follow request notification
			notificationID := uuid.Must(uuid.NewV4()).String()
			notificationMsg := actorName + " sent you a follow request."
			_, _ = db.ExecContext(r.Context(), `
				INSERT INTO notifications (id, recipient_id, initiator_id, type, reference_id, message, is_read, created_at)
				VALUES (?, ?, ?, 'follow_request', ?, ?, 0, datetime('now'))
			`, notificationID, targetID.String(), actorID.String(), reqID.String(), notificationMsg)

			if hub != nil {
				wsMsg := websocket.WebSocketMessage{
					Type: "notification",
					Data: map[string]any{
						"id":           notificationID,
						"recipient_id": targetID.String(),
						"initiator_id": actorID.String(),
						"type":         "follow_request",
						"reference_id": reqID.String(),
						"message":      notificationMsg,
						"is_read":      false,
						"created_at":   time.Now().UTC().Format(time.RFC3339),
					},
				}
				if payload, err := json.Marshal(wsMsg); err == nil {
					hub.BroadcastToRoom(targetID, payload)
				}
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{"status": "requested", "is_following": false, "is_requested": true})
			return
		}
	}
}

// UnfollowHandler returns an HTTP handler to unfollow a user or cancel a follow request.
func UnfollowHandler(svc *services.FollowService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actorStr := middleware.GetUserID(r)
		if actorStr == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		actorID, err := uuid.FromString(actorStr)
		if err != nil {
			http.Error(w, "invalid user id", http.StatusBadRequest)
			return
		}

		targetStr := r.PathValue("id")
		if targetStr == "" {
			targetStr = r.URL.Query().Get("id")
		}
		var targetID uuid.UUID
		if targetStr == "" {
			var p followRequestPayload
			if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
				http.Error(w, "missing target id", http.StatusBadRequest)
				return
			}
			if p.TargetID == uuid.Nil {
				http.Error(w, "missing target id", http.StatusBadRequest)
				return
			}
			targetID = p.TargetID
		} else {
			targetID, err = uuid.FromString(targetStr)
			if err != nil {
				http.Error(w, "invalid target id", http.StatusBadRequest)
				return
			}
		}

		// Delete follow relationship and any pending follow requests
		if err := svc.Unfollow(actorID, targetID); err != nil {
			http.Error(w, "failed to unfollow", http.StatusInternalServerError)
			return
		}
		_ = svc.CancelFollowRequest(actorID, targetID)

		w.WriteHeader(http.StatusNoContent)
	}
}

// ProfileHandler returns public profile information for a user.
// Expects GET /api/users?id=<user-id>
// ProfileHandler returns public profile information for a user.
// If the profile is private and the viewer is not the owner nor a follower,
// the handler returns a limited response with `locked: true` so the frontend
// can show a locked indicator instead of a hard 403.
func ProfileHandler(db *sql.DB, svc *services.UserService, followSvc *services.FollowService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			idStr := r.URL.Query().Get("id")
			if idStr == "" {
				writeJSON(w, http.StatusBadRequest, map[string]string{"message": "missing id"})
				return
			}

			id, err := uuid.FromString(idStr)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid id"})
				return
			}

			user, err := svc.GetByID(r.Context(), id)
			if err != nil {
				if errors.Is(err, services.ErrUserNotFound) {
					writeJSON(w, http.StatusNotFound, map[string]string{"message": "user not found"})
					return
				}
				writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "internal server error"})
				return
			}
			// Determine viewer identity (if any)
			actorStr := middleware.GetUserID(r)
			var (
				actorID     uuid.UUID
				isOwner     bool
				isFollowing bool
				isFollower  bool
				isRequested bool
			)
			if actorStr != "" {
				if aid, err := uuid.FromString(actorStr); err == nil {
					actorID = aid
					isOwner = (actorID == user.ID)
					if !isOwner && followSvc != nil {
						isFollowing = followSvc.IsFollowing(actorID, user.ID)
						isFollower = followSvc.IsFollowing(user.ID, actorID)
						isRequested = followSvc.IsPendingRequest(actorID, user.ID)
					}
				}
			}

			// If profile is private and viewer is neither owner nor follower,
			// return a limited locked response (frontend shows a locked indicator).
			if !user.IsPublic && !isOwner && !isFollowing {
				resp := map[string]interface{}{
					"id":           user.ID.String(),
					"first_name":   user.FirstName,
					"last_name":    user.LastName,
					"locked":       true,
					"is_owner":     false,
					"is_public":    user.IsPublic,
					"is_following": isFollowing,
					"isFollowing":  isFollowing,
					"is_follower":  isFollower,
					"isFollower":   isFollower,
					"is_requested": isRequested,
					"isRequested":  isRequested,
				}
				writeJSON(w, http.StatusOK, resp)
				return
			}

			resp := map[string]interface{}{
				"id":              user.ID.String(),
				"first_name":      user.FirstName,
				"last_name":       user.LastName,
				"nickname":        user.Nickname,
				"email":           user.Email,
				"date_of_birth":   user.DateOfBirth.Format("2006-01-02"),
				"avatar_image_id": nil,
				"avatar_url":      nil,
				"cover_image_id":  nil,
				"cover_url":       nil,
				"about_me":        user.AboutMe,
				"is_public":       user.IsPublic,
				"created_at":      user.CreatedAt,
				"is_owner":        isOwner,
				"is_following":    isFollowing,
				"isFollowing":     isFollowing,
				"is_follower":     isFollower,
				"isFollower":      isFollower,
				"is_requested":    isRequested,
				"isRequested":     isRequested,
			}
			var followersCount, followingCount int
			_ = db.QueryRowContext(r.Context(), "SELECT COUNT(1) FROM follows WHERE following_id = ?", user.ID.String()).Scan(&followersCount)
			_ = db.QueryRowContext(r.Context(), "SELECT COUNT(1) FROM follows WHERE follower_id = ?", user.ID.String()).Scan(&followingCount)
			resp["followersCount"] = followersCount
			resp["followingCount"] = followingCount

			if user.AvatarImageID != nil {
				resp["avatar_image_id"] = user.AvatarImageID.String()
				var imageURL sql.NullString
				err := db.QueryRowContext(r.Context(), "SELECT image_url FROM images WHERE id = ? LIMIT 1", user.AvatarImageID.String()).Scan(&imageURL)
				if err == nil && imageURL.Valid {
					resp["avatar_url"] = imageURL.String
				}
			}

			if user.CoverImageID != nil {
				resp["cover_image_id"] = user.CoverImageID.String()
				var imageURL sql.NullString
				err := db.QueryRowContext(r.Context(), "SELECT image_url FROM images WHERE id = ? LIMIT 1", user.CoverImageID.String()).Scan(&imageURL)
				if err == nil && imageURL.Valid {
					resp["cover_url"] = imageURL.String
				}
			}

			writeJSON(w, http.StatusOK, resp)
		case http.MethodPut:
			actorStr := middleware.GetUserID(r)
			if actorStr == "" {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
				return
			}
			actorID, err := uuid.FromString(actorStr)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid user id"})
				return
			}

			var payload updateProfileRequestPayload
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid payload"})
				return
			}

			upd := services.UpdateProfilePayload{}
			if payload.FirstName != nil {
				upd.FirstName = payload.FirstName
			}
			if payload.LastName != nil {
				upd.LastName = payload.LastName
			}
			if payload.Nickname != nil {
				upd.Nickname = payload.Nickname
			}
			if payload.AboutMe != nil {
				upd.AboutMe = payload.AboutMe
			}
			if payload.IsPublic != nil {
				upd.IsPublic = payload.IsPublic
			}
			if payload.AvatarImageID != nil {
				if *payload.AvatarImageID == "" {
					// handle empty string if needed
				} else if aid, err := uuid.FromString(*payload.AvatarImageID); err == nil {
					upd.AvatarImageID = &aid
				} else {
					writeJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid avatar image id"})
					return
				}
			}
			if payload.CoverImageID != nil {
				if *payload.CoverImageID == "" {
					// handle empty string if needed
				} else if cid, err := uuid.FromString(*payload.CoverImageID); err == nil {
					upd.CoverImageID = &cid
				} else {
					writeJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid cover image id"})
					return
				}
			}

			if err := svc.UpdateProfile(r.Context(), actorID, upd); err != nil {
				if errors.Is(err, services.ErrUserNotFound) {
					writeJSON(w, http.StatusNotFound, map[string]string{"message": "user not found"})
					return
				}
				writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "failed to update profile"})
				return
			}

			resp := map[string]interface{}{"message": "profile updated"}
			if payload.FirstName != nil {
				resp["first_name"] = *payload.FirstName
			}
			if payload.LastName != nil {
				resp["last_name"] = *payload.LastName
			}
			if payload.Nickname != nil {
				resp["nickname"] = *payload.Nickname
			}
			if payload.AboutMe != nil {
				resp["about_me"] = *payload.AboutMe
			}
			if payload.IsPublic != nil {
				resp["is_public"] = *payload.IsPublic
			}
			if payload.AvatarImageID != nil {
				resp["avatar_image_id"] = *payload.AvatarImageID
			}
			if payload.CoverImageID != nil {
				resp["cover_image_id"] = *payload.CoverImageID
			}
			writeJSON(w, http.StatusOK, resp)
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"message": "method not allowed"})
		}
	}
}

// ToggleVisibilityPayload is used to accept visibility updates from the client.
type ToggleVisibilityPayload struct {
	IsPublic bool `json:"is_public"`
}

// ToggleVisibilityHandler allows an authenticated user to switch their profile visibility.
func ToggleVisibilityHandler(svc *services.UserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"message": "method not allowed"})
			return
		}

		actorStr := middleware.GetUserID(r)
		if actorStr == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
			return
		}
		actorID, err := uuid.FromString(actorStr)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid user id"})
			return
		}

		var p ToggleVisibilityPayload
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid payload"})
			return
		}

		upd := services.UpdateProfilePayload{IsPublic: &p.IsPublic}
		if err := svc.UpdateProfile(r.Context(), actorID, upd); err != nil {
			if errors.Is(err, services.ErrUserNotFound) {
				writeJSON(w, http.StatusNotFound, map[string]string{"message": "user not found"})
				return
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "failed to update visibility"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]bool{"is_public": p.IsPublic})
	}
}

// DiscoverUsersHandler searches profiles in the database
func DiscoverUsersHandler(db *sql.DB, followSvc *services.FollowService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actorStr := middleware.GetUserID(r)
		if actorStr == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		actorID, err := uuid.FromString(actorStr)
		if err != nil {
			http.Error(w, "invalid user id", http.StatusBadRequest)
			return
		}

		q := r.URL.Query()
		query := q.Get("query")

		rows, err := db.QueryContext(r.Context(), `
			SELECT u.id, u.first_name, u.last_name, u.nickname, u.email, u.about_me, u.is_public, img.image_url
			FROM users u
			LEFT JOIN images img ON u.avatar_image_id = img.id
			WHERE (u.first_name LIKE ? OR u.last_name LIKE ? OR u.nickname LIKE ? OR u.email LIKE ?)
			  AND u.id != ?
			LIMIT 100
		`, "%"+query+"%", "%"+query+"%", "%"+query+"%", "%"+query+"%", actorStr)
		if err != nil {
			http.Error(w, "database query error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type DiscoverUserResponse struct {
			ID             string `json:"id"`
			Username       string `json:"username"`
			FullName       string `json:"fullName"`
			AvatarURL      string `json:"avatarUrl"`
			IsFollowing    bool   `json:"isFollowing"`
			IsRequested    bool   `json:"isRequested"`
			IsPrivate      bool   `json:"isPrivate"`
			IsPublic       bool   `json:"is_public"`
			FollowersCount int    `json:"followersCount"`
			Bio            string `json:"bio"`
		}

		users := []DiscoverUserResponse{}
		for rows.Next() {
			var id, firstName, lastName, nickname, email, aboutMe, avatarURL sql.NullString
			var isPublic int
			if err := rows.Scan(&id, &firstName, &lastName, &nickname, &email, &aboutMe, &isPublic, &avatarURL); err != nil {
				continue
			}

			userUUID, err := uuid.FromString(id.String)
			if err != nil {
				continue
			}

			username := nickname.String
			if username == "" {
				username = email.String
			}

			// Get follower count
			var followersCount int
			err = db.QueryRowContext(r.Context(), `
				SELECT COUNT(1) FROM follows WHERE following_id = ?
			`, id.String).Scan(&followersCount)
			if err != nil {
				followersCount = 0
			}

			bio := ""
			if aboutMe.Valid {
				bio = aboutMe.String
			}

			isFollower := followSvc.IsFollowing(actorID, userUUID)
			isReq := followSvc.IsPendingRequest(actorID, userUUID)
			isPriv := (isPublic == 0)

			users = append(users, DiscoverUserResponse{
				ID:             id.String,
				Username:       username,
				FullName:       firstName.String + " " + lastName.String,
				AvatarURL:      avatarURL.String,
				IsFollowing:    isFollower,
				IsRequested:    isReq,
				IsPrivate:      isPriv,
				IsPublic:       (isPublic == 1),
				FollowersCount: followersCount,
				Bio:            bio,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(users)
	}
}

// GetFollowersHandler returns a list of users who follow a given user (defaults to authenticated user)
func GetFollowersHandler(db *sql.DB, followSvc *services.FollowService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uidStr := r.URL.Query().Get("user_id")
		viewerIDStr := middleware.GetUserID(r)
		if viewerIDStr == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		if uidStr == "" {
			uidStr = viewerIDStr
		}

		userID, err := uuid.FromString(uidStr)
		if err != nil {
			http.Error(w, "invalid user id", http.StatusBadRequest)
			return
		}

		viewerID, err := uuid.FromString(viewerIDStr)
		if err != nil {
			http.Error(w, "invalid user id", http.StatusBadRequest)
			return
		}

		// Check privacy
		var isPublic bool
		err = db.QueryRowContext(r.Context(), "SELECT is_public FROM users WHERE id = ?", userID.String()).Scan(&isPublic)
		if err != nil {
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}

		isOwner := (viewerID == userID)
		isFollower := false
		if !isOwner && followSvc != nil {
			isFollower = followSvc.IsFollowing(viewerID, userID)
		}

		if !isPublic && !isOwner && !isFollower {
			http.Error(w, "forbidden: profile is private", http.StatusForbidden)
			return
		}

		followerIDs := followSvc.GetFollowers(userID)
		followers := make([]map[string]interface{}, 0, len(followerIDs))
		for _, fid := range followerIDs {
			user, err := services.NewUserService(db).GetByID(r.Context(), fid)
			if err != nil {
				continue
			}
			username := ""
			if user.Nickname != nil && *user.Nickname != "" {
				username = *user.Nickname
			} else {
				username = user.Email
			}
			isFollowing := followSvc.IsFollowing(viewerID, fid)
			isRequested := followSvc.IsPendingRequest(viewerID, fid)
			isPrivate := !user.IsPublic
			followers = append(followers, map[string]interface{}{
				"id":           user.ID.String(),
				"username":     username,
				"first_name":   user.FirstName,
				"last_name":    user.LastName,
				"isFollowing":  isFollowing,
				"is_following": isFollowing,
				"is_requested": isRequested,
				"isRequested":  isRequested,
				"isPrivate":    isPrivate,
				"is_public":    user.IsPublic,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"followers": followers})
	}
}

// GetFollowingHandler returns a list of users a given user follows (defaults to authenticated user).
func GetFollowingHandler(db *sql.DB, followSvc *services.FollowService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uidStr := r.URL.Query().Get("user_id")
		viewerIDStr := middleware.GetUserID(r)
		if viewerIDStr == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		if uidStr == "" {
			uidStr = viewerIDStr
		}

		userID, err := uuid.FromString(uidStr)
		if err != nil {
			http.Error(w, "invalid user id", http.StatusBadRequest)
			return
		}

		viewerID, err := uuid.FromString(viewerIDStr)
		if err != nil {
			http.Error(w, "invalid user id", http.StatusBadRequest)
			return
		}

		// Check privacy
		var isPublic bool
		err = db.QueryRowContext(r.Context(), "SELECT is_public FROM users WHERE id = ?", userID.String()).Scan(&isPublic)
		if err != nil {
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}

		isOwner := (viewerID == userID)
		isFollower := false
		if !isOwner && followSvc != nil {
			isFollower = followSvc.IsFollowing(viewerID, userID)
		}

		if !isPublic && !isOwner && !isFollower {
			http.Error(w, "forbidden: profile is private", http.StatusForbidden)
			return
		}

		followingIDs := followSvc.GetFollowing(userID)
		following := make([]map[string]interface{}, 0, len(followingIDs))
		userService := services.NewUserService(db)
		for _, fid := range followingIDs {
			user, err := userService.GetByID(r.Context(), fid)
			if err != nil {
				continue
			}
			username := ""
			if user.Nickname != nil && *user.Nickname != "" {
				username = *user.Nickname
			} else {
				username = user.Email
			}
			isFollowing := followSvc.IsFollowing(viewerID, fid)
			isRequested := followSvc.IsPendingRequest(viewerID, fid)
			isPrivate := !user.IsPublic
			following = append(following, map[string]interface{}{
				"id":           user.ID.String(),
				"username":     username,
				"first_name":   user.FirstName,
				"last_name":    user.LastName,
				"isFollowing":  isFollowing,
				"is_following": isFollowing,
				"is_requested": isRequested,
				"isRequested":  isRequested,
				"isPrivate":    isPrivate,
				"is_public":    user.IsPublic,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"following": following})
	}
}

// FollowStatusHandler checks if one user is following another
func FollowStatusHandler(svc *services.FollowService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actorStr := middleware.GetUserID(r)
		if actorStr == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		actorID, err := uuid.FromString(actorStr)
		if err != nil {
			http.Error(w, "invalid user id", http.StatusBadRequest)
			return
		}

		targetStr := r.URL.Query().Get("id")
		var targetID uuid.UUID
		if targetStr == "" {
			var p followRequestPayload
			if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
				http.Error(w, "missing target id", http.StatusBadRequest)
				return
			}
			if p.TargetID == uuid.Nil {
				http.Error(w, "missing target id", http.StatusBadRequest)
				return
			}
			targetID = p.TargetID
		} else {
			targetID, err = uuid.FromString(targetStr)
			if err != nil {
				http.Error(w, "invalid target id", http.StatusBadRequest)
				return
			}
		}

		isFollowing := svc.IsFollowing(actorID, targetID)
		isRequested := svc.IsPendingRequest(actorID, targetID)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{
			"is_following": isFollowing,
			"is_requested": isRequested,
		})
	}
}

// AcceptFollowRequestHandler handles POST /api/follow/{userId}/accept
func AcceptFollowRequestHandler(db *sql.DB, svc *services.FollowService, hub *websocket.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		loggedInUserStr := middleware.GetUserID(r)
		if loggedInUserStr == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		loggedInUserID, err := uuid.FromString(loggedInUserStr)
		if err != nil {
			http.Error(w, "invalid user id", http.StatusBadRequest)
			return
		}

		followerStr := r.PathValue("id")
		if followerStr == "" {
			http.Error(w, "missing follower id", http.StatusBadRequest)
			return
		}
		followerID, err := uuid.FromString(followerStr)
		if err != nil {
			http.Error(w, "invalid follower id", http.StatusBadRequest)
			return
		}

		// Accept the follow request
		if err := svc.AcceptFollowRequest(followerID, loggedInUserID); err != nil {
			http.Error(w, "failed to accept follow request", http.StatusInternalServerError)
			return
		}

		// Send notification to the follower
		var loggedInUserFirstName, loggedInUserLastName string
		var loggedInUserNickname *string
		_ = db.QueryRowContext(r.Context(), "SELECT first_name, last_name, nickname FROM users WHERE id = ?", loggedInUserStr).Scan(&loggedInUserFirstName, &loggedInUserLastName, &loggedInUserNickname)
		loggedInUserName := loggedInUserFirstName + " " + loggedInUserLastName
		if loggedInUserNickname != nil && *loggedInUserNickname != "" {
			loggedInUserName = *loggedInUserNickname
		}

		notificationID := uuid.Must(uuid.NewV4()).String()
		notificationMsg := loggedInUserName + " accepted your follow request."
		_, _ = db.ExecContext(r.Context(), `
			INSERT INTO notifications (id, recipient_id, initiator_id, type, reference_id, message, is_read, created_at)
			VALUES (?, ?, ?, 'new_follower', ?, ?, 0, datetime('now'))
		`, notificationID, followerStr, loggedInUserStr, loggedInUserStr, notificationMsg)

		if hub != nil {
			wsMsg := websocket.WebSocketMessage{
				Type: "notification",
				Data: map[string]any{
					"id":           notificationID,
					"recipient_id": followerStr,
					"initiator_id": loggedInUserStr,
					"type":         "new_follower",
					"reference_id": loggedInUserStr,
					"message":      notificationMsg,
					"is_read":      false,
					"created_at":   time.Now().UTC().Format(time.RFC3339),
				},
			}
			if payload, err := json.Marshal(wsMsg); err == nil {
				hub.BroadcastToRoom(followerID, payload)
			}
		}

		w.WriteHeader(http.StatusOK)
	}
}

// DeclineFollowRequestHandler handles POST /api/follow/{userId}/decline
func DeclineFollowRequestHandler(svc *services.FollowService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		loggedInUserStr := middleware.GetUserID(r)
		if loggedInUserStr == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		loggedInUserID, err := uuid.FromString(loggedInUserStr)
		if err != nil {
			http.Error(w, "invalid user id", http.StatusBadRequest)
			return
		}

		followerStr := r.PathValue("id")
		if followerStr == "" {
			http.Error(w, "missing follower id", http.StatusBadRequest)
			return
		}
		followerID, err := uuid.FromString(followerStr)
		if err != nil {
			http.Error(w, "invalid follower id", http.StatusBadRequest)
			return
		}

		if err := svc.DeclineFollowRequest(followerID, loggedInUserID); err != nil {
			http.Error(w, "failed to decline follow request", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}

// ListFollowRequestsHandler handles GET /api/follow/requests
func ListFollowRequestsHandler(db *sql.DB, svc *services.FollowService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		loggedInUserStr := middleware.GetUserID(r)
		if loggedInUserStr == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		loggedInUserID, err := uuid.FromString(loggedInUserStr)
		if err != nil {
			http.Error(w, "invalid user id", http.StatusBadRequest)
			return
		}

		reqs, err := svc.GetPendingFollowRequests(loggedInUserID)
		if err != nil {
			http.Error(w, "failed to load follow requests", http.StatusInternalServerError)
			return
		}

		type FollowRequestDetail struct {
			ID          string `json:"id"`
			FollowerID  string `json:"follower_id"`
			FollowingID string `json:"following_id"`
			Status      string `json:"status"`
			CreatedAt   string `json:"created_at"`
			Username    string `json:"username"`
			FullName    string `json:"full_name"`
		}

		res := []FollowRequestDetail{}
		for _, req := range reqs {
			var firstName, lastName string
			var nickname *string
			_ = db.QueryRowContext(r.Context(), "SELECT first_name, last_name, nickname FROM users WHERE id = ?", req.FollowerID.String()).Scan(&firstName, &lastName, &nickname)
			username := firstName + " " + lastName
			if nickname != nil && *nickname != "" {
				username = *nickname
			}
			res = append(res, FollowRequestDetail{
				ID:          req.ID.String(),
				FollowerID:  req.FollowerID.String(),
				FollowingID: req.FollowingID.String(),
				Status:      req.Status,
				CreatedAt:   req.CreatedAt.Format(time.RFC3339),
				Username:    username,
				FullName:    firstName + " " + lastName,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
	}
}
