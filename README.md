# Social Network

A Facebook-like social network built with a Next.js frontend, Go backend,
SQLite, migrations, sessions, cookies, uploads, and WebSockets.

## Features

- Registration and login with session cookies
- Profiles and profile visibility
- Posts, comments, privacy, and image/GIF uploads
- Followers and follow requests
- Groups, invitations, membership requests, and events
- Event responses: Going / Not going
- Private and group chat backend endpoints
- Notification backend endpoints

## Recommended Run: Docker

Requirements:

- Docker Engine
- Docker Compose v2

From the repository root:

```bash
docker compose up --build -d
docker compose ps
```

Open the application at `http://localhost:3001`.

The backend is available at `http://localhost:8080`. The frontend uses the
backend from the browser, so both ports must be available. Port `3001` is used
for the frontend to avoid conflicts with tools such as Gitea that commonly use
port `3000`.

View logs or stop the services:

```bash
docker compose logs -f backend frontend
docker compose down
```

The SQLite database is stored in the Docker volume `social-network-db`.
Uploaded files are stored in `backend/uploads`.

For a stronger session secret, create a repository-root `.env` file:

```env
SESSION_SECRET=replace-this-with-a-long-random-value
```

## Local Development

The backend requires Go 1.22 and CGO support because it uses SQLite. The
frontend requires Node.js 18 or newer.

Terminal 1:

```bash
cd backend
go run .
```

Terminal 2:

```bash
cd frontend
npm ci
cp .env.example .env.local
npm run dev
```

Open `http://localhost:3000` for local development. Do not open individual
component files directly; Next.js loads pages from `frontend/src/pages`.

If `go run .` reports a `snap-confine` or AppArmor error, the local Go
installation is failing before the project starts. Install Go outside Snap or
use the Docker workflow above.

## Project Layout

```text
backend/
	pkg/db/migrations/sqlite/
	pkg/handlers/
	pkg/models/
	server.go
frontend/
	src/components/
	src/context/
	src/lib/
	src/pages/
	src/styles/
docker-compose.yml
```

Migrations run automatically when the backend starts. The canonical frontend
implementations are under `frontend/src`; obsolete root-level duplicates have
been removed.

## Verification

```bash
cd frontend
npm run build
cd ..
docker compose build backend frontend
```

After starting the services, register an account at `/register`, then log in
at `/login` before opening protected pages such as `/groups`.

## Implementation Status

The Docker stack, migrations, authentication, profiles, posts, comments,
followers, groups, events, RSVP responses, chat endpoints, WebSocket server,
and notification endpoints are implemented and build successfully.

The frontend has working pages for authentication, feed, profiles, groups,
chat, and notifications. Some advanced presentation remains limited: richer
conversation discovery, complete live notification behavior, group posts and
group chat screens, and expanded profile activity views are follow-up work.

This is a working project foundation, but it should not be described as a
complete production-ready implementation of every requirement in the original
brief until those remaining frontend workflows are finished and tested.

