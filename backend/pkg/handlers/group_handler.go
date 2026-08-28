package handlers

import (
	"database/sql"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/auth"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/models"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/utils"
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
	Privacy     string `json:"privacy"`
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
	var imagePath string
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			person3Error(w, http.StatusBadRequest, "invalid form data")
			return
		}
		req.Title, req.Description, req.Privacy = r.FormValue("title"), r.FormValue("description"), r.FormValue("privacy")
		if file := singleGroupUpload(r); file != nil {
			imagePath, err = utils.SaveUpload(file)
			if err != nil {
				person3Error(w, http.StatusBadRequest, err.Error())
				return
			}
		}
	} else if err := person3DecodeJSON(r, &req); err != nil {
		person3Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Privacy == "" {
		req.Privacy = "public"
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	if req.Title == "" || req.Description == "" || (req.Privacy != "public" && req.Privacy != "private") {
		person3Error(w, http.StatusBadRequest, "title and description are required")
		return
	}
	removeImageOnFailure := true
	defer func() {
		if removeImageOnFailure && imagePath != "" {
			_ = os.Remove(imagePath)
		}
	}()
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
		INSERT INTO groups (id, title, description, image_path, privacy, creator_id, created_at)
		VALUES (?, ?, ?, NULLIF(?, ''), ?, ?, ?)
	`, id, req.Title, req.Description, imagePath, req.Privacy, fmt.Sprint(user.ID), now); err != nil {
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
		ID: id, Title: req.Title, Description: req.Description, ImagePath: imagePath, Privacy: req.Privacy,
		CreatorID: fmt.Sprint(user.ID), CreatedAt: now,
	})
	removeImageOnFailure = false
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
			SELECT g.id, g.title, g.description, COALESCE(g.image_path, ''), g.privacy, g.creator_id, g.created_at,
			       (SELECT COUNT(*) FROM group_members gm WHERE gm.group_id = g.id),
			       EXISTS(SELECT 1 FROM group_members gm WHERE gm.group_id = g.id AND gm.user_id = ?),
			       EXISTS(SELECT 1 FROM group_invitations gi WHERE gi.group_id = g.id AND gi.invited_user_id = ? AND gi.type = 'join_request' AND gi.status = 'pending')
			FROM groups g ORDER BY g.created_at DESC
		`, userID, userID)
	} else {
		like := "%" + q + "%"
		rows, err = h.DB.Query(`
			SELECT g.id, g.title, g.description, COALESCE(g.image_path, ''), g.privacy, g.creator_id, g.created_at,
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
		if err := rows.Scan(&g.ID, &g.Title, &g.Description, &g.ImagePath, &g.Privacy, &g.CreatorID, &g.CreatedAt, &memberCount, &isMember, &isPending); err != nil {
			person3Error(w, http.StatusInternalServerError, "failed to read groups")
			return
		}
		groups = append(groups, map[string]any{
			"id": g.ID, "title": g.Title, "description": g.Description, "image_path": g.ImagePath, "privacy": g.Privacy,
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
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		person3Error(w, http.StatusBadRequest, "group id is required")
		return
	}

	var g models.Group
	err = h.DB.QueryRow(`
		SELECT id, title, description, COALESCE(image_path, ''), privacy, creator_id, created_at
		FROM groups WHERE id = ?
	`, id).Scan(&g.ID, &g.Title, &g.Description, &g.ImagePath, &g.Privacy, &g.CreatorID, &g.CreatedAt)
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
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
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
	if err := rows.Err(); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to read group members")
		return
	}
	person3JSON(w, http.StatusOK, map[string]any{"members": members})
}

func (h *GroupHandler) Invite(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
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
		var groupTitle, inviterName string
		_ = h.DB.QueryRow(`
			SELECT g.title, TRIM(u.first_name || ' ' || u.last_name)
			FROM groups g JOIN users u ON u.id = ? WHERE g.id = ?
		`, fmt.Sprint(user.ID), id).Scan(&groupTitle, &inviterName)
		_ = h.Notifications.CreateNotification(req.UserID, "group_invitation", map[string]string{
			"group_id": id, "group_title": groupTitle, "invited_by": fmt.Sprint(user.ID),
			"invited_by_name": inviterName, "invitation_id": invID,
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
	var privacy string
	if err := h.DB.QueryRow(`SELECT privacy FROM groups WHERE id = ?`, id).Scan(&privacy); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to load group privacy")
		return
	}
	if privacy == "public" {
		if _, err := h.DB.Exec(`INSERT INTO group_members (group_id, user_id, role, joined_at) VALUES (?, ?, 'member', ?)`, id, fmt.Sprint(user.ID), time.Now().UTC()); err != nil {
			person3Error(w, http.StatusInternalServerError, "failed to join group")
			return
		}
		person3JSON(w, http.StatusCreated, map[string]string{"status": "joined"})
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
		var groupTitle, requesterName string
		_ = h.DB.QueryRow(`
			SELECT g.title, TRIM(u.first_name || ' ' || u.last_name)
			FROM groups g JOIN users u ON u.id = ? WHERE g.id = ?
		`, fmt.Sprint(user.ID), id).Scan(&groupTitle, &requesterName)
		_ = h.Notifications.CreateNotification(creatorID, "group_join_request", map[string]string{
			"group_id": id, "group_title": groupTitle, "requested_by": fmt.Sprint(user.ID),
			"requested_by_name": requesterName, "request_id": requestID,
		})
	}
	person3JSON(w, http.StatusCreated, map[string]string{"request_id": requestID, "status": "pending"})
}

func (h *GroupHandler) Leave(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if !h.isMember(id, fmt.Sprint(user.ID)) {
		person3Error(w, http.StatusForbidden, "group membership required")
		return
	}
	var role string
	if err := h.DB.QueryRow(`SELECT role FROM group_members WHERE group_id = ? AND user_id = ?`, id, fmt.Sprint(user.ID)).Scan(&role); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to load membership")
		return
	}
	if role == "creator" || (role == "admin" && h.adminCount(id) == 1) {
		person3Error(w, http.StatusConflict, "the only admin cannot leave the group")
		return
	}
	if _, err := h.DB.Exec(`DELETE FROM group_members WHERE group_id = ? AND user_id = ?`, id, fmt.Sprint(user.ID)); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to leave group")
		return
	}
	person3JSON(w, http.StatusOK, map[string]string{"status": "left"})
}

func (h *GroupHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if !h.isAdmin(id, fmt.Sprint(user.ID)) {
		person3Error(w, http.StatusForbidden, "admin membership required")
		return
	}
	var req createGroupRequest
	if err := person3DecodeJSON(r, &req); err != nil {
		person3Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Title, req.Description = strings.TrimSpace(req.Title), strings.TrimSpace(req.Description)
	if req.Title == "" || req.Description == "" || (req.Privacy != "public" && req.Privacy != "private") {
		person3Error(w, http.StatusBadRequest, "title, description and valid privacy are required")
		return
	}
	if _, err := h.DB.Exec(`UPDATE groups SET title = ?, description = ?, privacy = ? WHERE id = ?`, req.Title, req.Description, req.Privacy, id); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to update group")
		return
	}
	person3JSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *GroupHandler) ManageMember(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	groupID, memberID := strings.TrimSpace(r.PathValue("id")), strings.TrimSpace(r.PathValue("memberID"))
	if !h.isAdmin(groupID, fmt.Sprint(user.ID)) {
		person3Error(w, http.StatusForbidden, "admin membership required")
		return
	}
	if memberID == fmt.Sprint(user.ID) {
		person3Error(w, http.StatusConflict, "you cannot manage your own membership")
		return
	}
	var action struct {
		Action string `json:"action"`
	}
	if err := person3DecodeJSON(r, &action); err != nil {
		person3Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	switch strings.ToLower(strings.TrimSpace(action.Action)) {
	case "remove":
		if _, err := h.DB.Exec(`DELETE FROM group_members WHERE group_id = ? AND user_id = ? AND role <> 'creator'`, groupID, memberID); err != nil {
			person3Error(w, http.StatusInternalServerError, "failed to remove member")
			return
		}
	case "promote", "demote":
		role := "admin"
		if action.Action == "demote" {
			role = "member"
		}
		if _, err := h.DB.Exec(`UPDATE group_members SET role = ? WHERE group_id = ? AND user_id = ? AND role <> 'creator'`, role, groupID, memberID); err != nil {
			person3Error(w, http.StatusInternalServerError, "failed to update member role")
			return
		}
	default:
		person3Error(w, http.StatusBadRequest, "action must be remove, promote or demote")
		return
	}
	person3JSON(w, http.StatusOK, map[string]string{"status": "updated"})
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
		SELECT gi.id, gi.group_id, gi.invited_by, gi.invited_user_id, gi.type, gi.status, gi.created_at,
		       g.title, TRIM(u.first_name || ' ' || u.last_name)
		FROM group_invitations gi
		JOIN groups g ON g.id = gi.group_id
		JOIN users u ON u.id = CASE WHEN gi.type = 'invite' THEN gi.invited_by ELSE gi.invited_user_id END
		WHERE gi.status = 'pending'
		  AND ((gi.type = 'invite' AND gi.invited_user_id = ?)
		       OR (gi.type = 'join_request' AND EXISTS (
			SELECT 1 FROM groups g WHERE g.id = gi.group_id AND g.creator_id = ?
		)))
		ORDER BY gi.created_at DESC
	`, userID, userID)
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to load invitations")
		return
	}
	defer rows.Close()
	items := make([]models.GroupInvitation, 0)
	for rows.Next() {
		var inv models.GroupInvitation
		if err := rows.Scan(&inv.ID, &inv.GroupID, &inv.InvitedBy, &inv.InvitedUserID, &inv.Type, &inv.Status, &inv.CreatedAt, &inv.GroupTitle, &inv.ActorName); err != nil {
			person3Error(w, http.StatusInternalServerError, "failed to read invitations")
			return
		}
		items = append(items, inv)
	}
	if err := rows.Err(); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to read invitations")
		return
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

func (h *GroupHandler) isAdmin(groupID, userID string) bool {
	var exists bool
	return h.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ? AND role IN ('creator', 'admin'))`, groupID, userID).Scan(&exists) == nil && exists
}

func (h *GroupHandler) adminCount(groupID string) int {
	var count int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM group_members WHERE group_id = ? AND role IN ('creator', 'admin')`, groupID).Scan(&count)
	return count
}

func singleGroupUpload(r *http.Request) *multipart.FileHeader {
	if r.MultipartForm == nil || len(r.MultipartForm.File["image"]) == 0 {
		return nil
	}
	return r.MultipartForm.File["image"][0]
}
