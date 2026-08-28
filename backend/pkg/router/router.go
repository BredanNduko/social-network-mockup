package router

import (
	"database/sql"
	"net/http"

	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/auth"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/handlers"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/middleware"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/utils"
	ws "learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/websocket"
)

func New(db *sql.DB, sessions *auth.SessionManager) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))
	authHandler := handlers.NewAuthHandler(db, sessions)
	mux.HandleFunc("POST /api/register", authHandler.Register)
	mux.HandleFunc("POST /api/login", authHandler.Login)
	mux.HandleFunc("POST /api/logout", authHandler.Logout)
	mux.HandleFunc("GET /api/profile/me", func(w http.ResponseWriter, r *http.Request) {
		user, err := auth.GetUserFromRequest(r)
		if err != nil {
			utils.Error(w, http.StatusUnauthorized, "unauthorized", err.Error())
			return
		}
		utils.JSON(w, http.StatusOK, map[string]any{"data": user})
	})
	users := handlers.NewUserHandler(db)
	mux.HandleFunc("GET /api/profile/search", users.Search)
	mux.HandleFunc("GET /api/profile/{id}", users.GetProfile)
	mux.HandleFunc("PATCH /api/profile/visibility", users.UpdateVisibility)

	posts := handlers.NewPostHandler(db)
	mux.HandleFunc("POST /api/posts", posts.CreatePost)
	mux.HandleFunc("GET /api/feed", posts.GetFeed)
	mux.HandleFunc("GET /api/posts/{id}", posts.GetPost)
	mux.HandleFunc("GET /api/posts/{id}/reactions", posts.ReactionState)
	mux.HandleFunc("POST /api/posts/{id}/reactions", posts.React)
	mux.HandleFunc("DELETE /api/posts/{id}/reactions", posts.Unreact)

	comments := handlers.NewCommentHandler(db)
	mux.HandleFunc("POST /api/posts/{id}/comments", comments.CreateComment)
	mux.HandleFunc("GET /api/posts/{id}/comments", comments.GetComments)
	mux.HandleFunc("GET /api/posts/{id}/comments/count", comments.CommentCount)
	mux.HandleFunc("PATCH /api/comments/{id}", comments.UpdateComment)
	mux.HandleFunc("DELETE /api/comments/{id}", comments.DeleteComment)

	notifications := handlers.NewNotificationHandler(db)
	follows := handlers.NewFollowHandler(db, notifications)
	mux.HandleFunc("POST /api/follow/{id}", follows.Follow)
	mux.HandleFunc("POST /api/follow/{id}/accept", follows.Accept)
	mux.HandleFunc("POST /api/follow/{id}/decline", follows.Decline)
	mux.HandleFunc("DELETE /api/follow/{id}", follows.Unfollow)

	mux.HandleFunc("GET /api/notifications", notifications.List)
	mux.HandleFunc("PATCH /api/notifications/{id}/read", notifications.MarkRead)
	mux.HandleFunc("PATCH /api/notifications/read-all", notifications.MarkAllRead)

	groups := handlers.NewGroupHandler(db, notifications)
	mux.HandleFunc("POST /api/groups", groups.Create)
	mux.HandleFunc("GET /api/groups", groups.List)
	mux.HandleFunc("GET /api/groups/{id}", groups.Get)
	mux.HandleFunc("GET /api/groups/{id}/members", groups.Members)
	mux.HandleFunc("PATCH /api/groups/{id}", groups.Update)
	mux.HandleFunc("DELETE /api/groups/{id}/membership", groups.Leave)
	mux.HandleFunc("PATCH /api/groups/{id}/members/{memberID}", groups.ManageMember)
	mux.HandleFunc("POST /api/groups/{id}/invite", groups.Invite)
	mux.HandleFunc("POST /api/groups/{id}/join", groups.RequestJoin)
	mux.HandleFunc("PATCH /api/groups/invitations/{id}", groups.DecideInvitation)
	mux.HandleFunc("GET /api/groups/invitations", groups.Invitations)
	events := handlers.NewEventHandler(db, notifications)
	mux.HandleFunc("POST /api/groups/{id}/events", events.Create)
	mux.HandleFunc("GET /api/groups/{id}/events", events.List)
	mux.HandleFunc("GET /api/groups/{id}/posts", posts.GetGroupPosts)
	mux.HandleFunc("POST /api/events/{id}/rsvp", events.RSVP)

	chat := handlers.NewChatHandler(db)
	mux.HandleFunc("GET /api/chat/people", chat.People)
	mux.HandleFunc("GET /api/chat/private/{id}", chat.PrivateHistory)
	mux.HandleFunc("POST /api/chat/private", chat.SendPrivate)
	mux.HandleFunc("GET /api/chat/groups/{id}", chat.GroupHistory)
	mux.HandleFunc("POST /api/chat/groups/{id}", chat.SendGroup)

	hub := ws.NewHub()
	notifications.SetHub(hub)
	mux.Handle("/ws", ws.NewHandler(db, hub))
	protected := middleware.RequireAuth(sessions, mux)
	return middleware.LoggingAndCORS(protected)
}
