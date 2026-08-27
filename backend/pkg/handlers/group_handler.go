package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/auth"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/models"
)

type GroupHandler struct {
	DB            *sql.DB
	Notifications *NotificationHandler
}

func NewGroupHandler(db *sql.DB, notifications *NotificationHandler) *GroupHandler {
	return &GroupHandler{DB: db, Notifications: notifications}
}

type createGroupRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type groupInviteRequest struct {
	UserID string `json:"user_id"`
}

type invitationDecisionRequest struct {
	Action string `json:"action"`
}

func (h *GroupHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var req createGroupRequest
	if err := person3DecodeJSON(r, &req); err != nil {
		person3Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	if req.Title == "" || req.Description == "" {
		person3Error(w, http.StatusBadRequest, "title and description are required")
		return
	}
	if len([]rune(req.Title)) > 150 || len([]rune(req.Description)) > 2000 {
		person3Error(w, http.StatusBadRequest, "title or description is too long")
		return
	}

	id, err := newPerson3ID()
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to generate group id")
		return
	}
	now := time.Now().UTC()
	tx, err := h.DB.Begin()
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to start transaction")
		return
	}
	defer tx.Rollback()

	if _, err = tx.Exec(`
		INSERT INTO groups (id, title, description, creator_id, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, id, req.Title, req.Description, fmt.Sprint(user.ID), now); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to create group")
		return
	}
	if _, err = tx.Exec(`
		INSERT INTO group_members (group_id, user_id, role, joined_at)
		VALUES (?, ?, 'creator', ?)
	`, id, fmt.Sprint(user.ID), now); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to create group membership")
		return
	}
	if err = tx.Commit(); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to commit group")
		return
	}

	person3JSON(w, http.StatusCreated, models.Group{
		ID: id, Title: req.Title, Description: req.Description,
		CreatorID: fmt.Sprint(user.ID), CreatedAt: now,
	})
}

func (h *GroupHandler) List(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	userID := fmt.Sprint(user.ID)

	var rows *sql.Rows
	if q == "" {
		rows, err = h.DB.Query(`
			SELECT g.id, g.title, g.description, g.creator_id, g.created_at,
			       (SELECT COUNT(*) FROM group_members gm WHERE gm.group_id = g.id),
			       EXISTS(SELECT 1 FROM group_members gm WHERE gm.group_id = g.id AND gm.user_id = ?),
			       EXISTS(SELECT 1 FROM group_invitations gi WHERE gi.group_id = g.id AND gi.invited_user_id = ? AND gi.type = 'join_request' AND gi.status = 'pending')
			FROM groups g ORDER BY g.created_at DESC
		`, userID, userID)
	} else {
		like := "%" + q + "%"
		rows, err = h.DB.Query(`
			SELECT g.id, g.title, g.description, g.creator_id, g.created_at,
			       (SELECT COUNT(*) FROM group_members gm WHERE gm.group_id = g.id),
			       EXISTS(SELECT 1 FROM group_members gm WHERE gm.group_id = g.id AND gm.user_id = ?),
			       EXISTS(SELECT 1 FROM group_invitations gi WHERE gi.group_id = g.id AND gi.invited_user_id = ? AND gi.type = 'join_request' AND gi.status = 'pending')
			FROM groups g
			WHERE title LIKE ? OR description LIKE ?
			ORDER BY created_at DESC
		`, userID, userID, like, like)
	}
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to load groups")
		return
	}
	defer rows.Close()

	groups := make([]any, 0)
	for rows.Next() {
		var g models.Group
		var memberCount int
		var isMember, isPending bool
		if err := rows.Scan(&g.ID, &g.Title, &g.Description, &g.CreatorID, &g.CreatedAt, &memberCount, &isMember, &isPending); err != nil {
			person3Error(w, http.StatusInternalServerError, "failed to read groups")
			return
		}
		groups = append(groups, map[string]any{
			"id": g.ID, "title": g.Title, "description": g.Description,
			"creator_id": g.CreatorID, "created_at": g.CreatedAt,
			"member_count": memberCount, "is_member": isMember, "is_pending": isPending,
		})
	}
	if err := rows.Err(); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to read groups")
		return
	}
	person3JSON(w, http.StatusOK, map[string]any{"groups": groups})
}

func (h *GroupHandler) Get(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	id, err := person3PathID(r.URL.Path, "/groups/")
	if err != nil {
		person3Error(w, http.StatusBadRequest, "group id is required")
		return
	}

	var g models.Group
	err = h.DB.QueryRow(`
		SELECT id, title, description, creator_id, created_at
		FROM groups WHERE id = ?
	`, id).Scan(&g.ID, &g.Title, &g.Description, &g.CreatorID, &g.CreatedAt)
	if err == sql.ErrNoRows {
		person3Error(w, http.StatusNotFound, "group not found")
		return
	}
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to load group")
		return
	}
	var count int
	if err := h.DB.QueryRow(`SELECT COUNT(*) FROM group_members WHERE group_id = ?`, id).Scan(&count); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to count group members")
		return
	}
	userID := fmt.Sprint(user.ID)
	var member bool
	if err := h.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ?)`, id, userID).Scan(&member); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to check membership")
		return
	}
	var pending bool
	if err := h.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM group_invitations WHERE group_id = ? AND invited_user_id = ? AND type = 'join_request' AND status = 'pending')`, id, userID).Scan(&pending); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to check join request")
		return
	}
	person3JSON(w, http.StatusOK, map[string]any{
		"group": g, "member_count": count, "is_member": member, "is_pending": pending,
	})
}

func (h *GroupHandler) Members(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	id, err := person3PathID(r.URL.Path, "/groups/")
	if err != nil {
		person3Error(w, http.StatusBadRequest, "group id is required")
		return
	}
	if !h.isMember(id, fmt.Sprint(user.ID)) {
		person3Error(w, http.StatusForbidden, "group membership required")
		return
	}

	rows, err := h.DB.Query(`
		SELECT gm.user_id, gm.role, gm.joined_at,
		       u.first_name, u.last_name, COALESCE(u.nickname, ''),
		       COALESCE(u.avatar_path, ''), u.is_public
		FROM group_members gm
		JOIN users u ON u.id = gm.user_id
		WHERE gm.group_id = ?
		ORDER BY gm.joined_at ASC
	`, id)
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to load group members")
		return
	}
	defer rows.Close()

	members := make([]models.GroupMember, 0)
	for rows.Next() {
		var m models.GroupMember
		var profile models.PublicProfile
		m.GroupID = id
		if err := rows.Scan(&m.UserID, &m.Role, &m.JoinedAt, &profile.FirstName, &profile.LastName, &profile.Nickname, &profile.AvatarPath, &profile.IsPublic); err != nil {
			person3Error(w, http.StatusInternalServerError, "failed to read group members")
			return
		}
		profile.ID = parseUserID(m.UserID)
		profile.IsPrivate = !profile.IsPublic
		m.User = &profile
		members = append(members, m)
	}
	person3JSON(w, http.StatusOK, map[string]any{"members": members})
}

func (h *GroupHandler) Invite(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/groups/"), "/invite")
	id = strings.Trim(id, "/")
	if id == "" {
		person3Error(w, http.StatusBadRequest, "group id is required")
		return
	}
	if !h.isMember(id, fmt.Sprint(user.ID)) {
		person3Error(w, http.StatusForbidden, "only group members can invite users")
		return
	}
	var req groupInviteRequest
	if err := person3DecodeJSON(r, &req); err != nil {
		person3Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.UserID = strings.TrimSpace(req.UserID)
	if req.UserID == "" || req.UserID == fmt.Sprint(user.ID) {
		person3Error(w, http.StatusBadRequest, "valid user_id is required")
		return
	}
	if !h.userExists(req.UserID) {
		person3Error(w, http.StatusNotFound, "user not found")
		return
	}
	if h.isMember(id, req.UserID) {
		person3Error(w, http.StatusConflict, "user is already a member")
		return
	}

	invID, err := newPerson3ID()
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to generate invitation id")
		return
	}
	_, err = h.DB.Exec(`
		INSERT INTO group_invitations
		(id, group_id, invited_by, invited_user_id, type, status, created_at)
		VALUES (?, ?, ?, ?, 'invite', 'pending', ?)
	`, invID, id, fmt.Sprint(user.ID), req.UserID, time.Now().UTC())
	if err != nil {
		person3Error(w, http.StatusConflict, "a pending invitation already exists")
		return
	}
	if h.Notifications != nil {
		_ = h.Notifications.CreateNotification(req.UserID, "group_invitation", map[string]string{
			"group_id": id, "invited_by": fmt.Sprint(user.ID), "invitation_id": invID,
		})
	}
	person3JSON(w, http.StatusCreated, models.GroupInvitation{
		ID: invID, GroupID: id, InvitedBy: fmt.Sprint(user.ID), InvitedUserID: req.UserID,
		Type: "invite", Status: "pending",
	})
}

func (h *GroupHandler) RequestJoin(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" || !h.groupExists(id) {
		person3Error(w, http.StatusNotFound, "group not found")
		return
	}
	if h.isMember(id, fmt.Sprint(user.ID)) {
		person3Error(w, http.StatusConflict, "you are already a member")
		return
	}
	requestID, err := newPerson3ID()
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to generate request id")
		return
	}
	_, err = h.DB.Exec(`
		INSERT INTO group_invitations
		(id, group_id, invited_by, invited_user_id, type, status, created_at)
		VALUES (?, ?, ?, ?, 'join_request', 'pending', ?)
	`, requestID, id, fmt.Sprint(user.ID), fmt.Sprint(user.ID), time.Now().UTC())
	if err != nil {
		person3Error(w, http.StatusConflict, "a pending join request already exists")
		return
	}
	var creatorID string
	if err := h.DB.QueryRow(`SELECT creator_id FROM groups WHERE id = ?`, id).Scan(&creatorID); err == nil && h.Notifications != nil {
		_ = h.Notifications.CreateNotification(creatorID, "group_join_request", map[string]string{
			"group_id": id, "requested_by": fmt.Sprint(user.ID), "request_id": requestID,
		})
	}
	person3JSON(w, http.StatusCreated, map[string]string{"request_id": requestID, "status": "pending"})
}

func (h *GroupHandler) DecideInvitation(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	invitationID := strings.TrimSpace(r.PathValue("id"))
	if invitationID == "" {
		person3Error(w, http.StatusBadRequest, "invitation id is required")
		return
	}
	var req invitationDecisionRequest
	if err := person3DecodeJSON(r, &req); err != nil {
		person3Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Action = strings.ToLower(strings.TrimSpace(req.Action))
	if req.Action != "accept" && req.Action != "decline" {
		person3Error(w, http.StatusBadRequest, "action must be accept or decline")
		return
	}

	var inv models.GroupInvitation
	err = h.DB.QueryRow(`
		SELECT id, group_id, invited_by, invited_user_id, type, status, created_at
		FROM group_invitations WHERE id = ? AND status = 'pending'
	`, invitationID).Scan(&inv.ID, &inv.GroupID, &inv.InvitedBy, &inv.InvitedUserID, &inv.Type, &inv.Status, &inv.CreatedAt)
	if err == sql.ErrNoRows {
		person3Error(w, http.StatusNotFound, "pending invitation/request not found")
		return
	}
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to load invitation")
		return
	}

	var authorized bool
	if inv.Type == "invite" {
		authorized = inv.InvitedUserID == fmt.Sprint(user.ID)
	} else {
		authorized = h.isCreator(inv.GroupID, fmt.Sprint(user.ID))
	}
	if !authorized {
		person3Error(w, http.StatusForbidden, "you cannot decide this invitation or request")
		return
	}

	status := "declined"
	if req.Action == "accept" {
		status = "accepted"
	}
	tx, err := h.DB.Begin()
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to start transaction")
		return
	}
	defer tx.Rollback()

	if status == "accepted" {
		if _, err = tx.Exec(`
			INSERT OR IGNORE INTO group_members (group_id, user_id, role, joined_at)
			VALUES (?, ?, 'member', ?)
		`, inv.GroupID, inv.InvitedUserID, time.Now().UTC()); err != nil {
			person3Error(w, http.StatusInternalServerError, "failed to add group member")
			return
		}
	}
	if _, err = tx.Exec(`UPDATE group_invitations SET status = ? WHERE id = ?`, status, inv.ID); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to update invitation")
		return
	}
	if err = tx.Commit(); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to commit invitation decision")
		return
	}

	if inv.Type == "join_request" && h.Notifications != nil {
		typeName := "group_join_request_declined"
		if status == "accepted" {
			typeName = "group_join_request_accepted"
		}
		_ = h.Notifications.CreateNotification(inv.InvitedUserID, typeName, map[string]string{
			"group_id": inv.GroupID, "request_id": inv.ID,
		})
	}
	person3JSON(w, http.StatusOK, map[string]string{"status": status})
}

func (h *GroupHandler) Invitations(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	userID := fmt.Sprint(user.ID)
	rows, err := h.DB.Query(`
		SELECT gi.id, gi.group_id, gi.invited_by, gi.invited_user_id, gi.type, gi.status, gi.created_at
		FROM group_invitations gi
		WHERE gi.status = 'pending'
		  AND (gi.invited_user_id = ? OR gi.invited_by = ?
		       OR (gi.type = 'join_request' AND EXISTS (
			SELECT 1 FROM groups g WHERE g.id = gi.group_id AND g.creator_id = ?
		)))
		ORDER BY gi.created_at DESC
	`, userID, userID, userID)
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to load invitations")
		return
	}
	defer rows.Close()
	items := make([]models.GroupInvitation, 0)
	for rows.Next() {
		var inv models.GroupInvitation
		if err := rows.Scan(&inv.ID, &inv.GroupID, &inv.InvitedBy, &inv.InvitedUserID, &inv.Type, &inv.Status, &inv.CreatedAt); err != nil {
			person3Error(w, http.StatusInternalServerError, "failed to read invitations")
			return
		}
		items = append(items, inv)
	}
	person3JSON(w, http.StatusOK, map[string]any{"invitations": items})
}

func parseUserID(value string) int64 {
	id, _ := strconv.ParseInt(value, 10, 64)
	return id
}

func (h *GroupHandler) groupExists(id string) bool {
	var exists bool
	return h.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM groups WHERE id = ?)`, id).Scan(&exists) == nil && exists
}
func (h *GroupHandler) userExists(id string) bool {
	var exists bool
	return h.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)`, id).Scan(&exists) == nil && exists
}
func (h *GroupHandler) isMember(groupID, userID string) bool {
	var exists bool
	return h.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ?)`, groupID, userID).Scan(&exists) == nil && exists
}
func (h *GroupHandler) isCreator(groupID, userID string) bool {
	var exists bool
	return h.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM groups WHERE id = ? AND creator_id = ?)`, groupID, userID).Scan(&exists) == nil && exists
}
