# Social Network

A Facebook-like social network built with a Next.js frontend and a Go backend using SQLite, migrations, session cookies, image uploads and WebSockets.

**Try it:** https://bredan-nduko.vercel.app/demo/social-network/ (a demo that runs in your browser, where you can switch between four people)

Built by a team at Zone01 Kisumu.

## Implemented requirements

- Registration and login with session cookies
- Optional JPEG, PNG and GIF avatar uploads
- Public and private profiles
- Follow, unfollow, accept and decline follow requests
- Public, followers-only and selected-follower post privacy
- Image/GIF posts and comments
- Groups, member invitations and join requests
- Group-only posts, comments and common chat rooms
- Group events with Going / Not going responses
- Real-time private and group chat over WebSockets
- Emoji/unicode-safe chat messages
- Real-time notifications for follow requests, group invitations, group requests and group events
- Notification read/unread state
- SQLite migrations and seeded demo data
- Separate backend and frontend Docker images
- `build.sh` for building and starting the complete stack

## Requirements

### Docker workflow (recommended)

Install Docker Engine and Docker Compose v2, then run from the repository root:

```bash
./build.sh
```

Or:

```bash
docker compose up --build -d
docker compose ps
```

Open the application at `http://localhost:3001`. The API is available at `http://localhost:8080`.

The SQLite database is stored in the `social-network-db` Docker volume. Uploaded files are stored under `backend/uploads`.

To stop the stack:

```bash
docker compose down
```

To remove the database volume and start with a completely fresh database:

```bash
docker compose down -v
./build.sh
```

### Local development

The backend requires Go 1.22 with CGO support. The frontend requires Node.js 20.9 or newer.

Backend:

```bash
cd backend
# Defaults work for local development. If you want custom values, export
# PORT, DB_PATH and SESSION_SECRET before starting the server.
go run .
```

Frontend, in another terminal:

```bash
cd frontend
npm ci
cp .env.example .env.local
npm run dev
```

Open `http://localhost:3000` for local frontend development.

## Demo accounts

The seed migration creates three accounts. Password for all three is `password`.

| Email | Profile |
| --- | --- |
| `alice@example.com` | Public / group creator |
| `bob@example.com` | Private / group member |
| `carol@example.com` | Public |

The seed is applied automatically on a fresh database because migrations run during backend startup.

## Useful verification commands

Backend tests/build:

```bash
cd backend
go test ./...
go vet ./...
```

Frontend production build:

```bash
cd frontend
npm ci
npm run build
```

Docker verification:

```bash
docker compose build backend frontend
docker compose up -d
docker ps -a
```

## Project layout

```text
backend/
├── pkg/
│   ├── auth/
│   ├── db/
│   │   ├── migrations/sqlite/
│   │   └── sqlite/
│   ├── handlers/
│   ├── middleware/
│   ├── models/
│   ├── router/
│   ├── utils/
│   └── websocket/
└── server.go
frontend/
├── src/
│   ├── components/
│   ├── context/
│   ├── lib/
│   ├── pages/
│   └── styles/
├── Dockerfile
└── package.json
docker-compose.yml
build.sh
```

Migrations are kept under `backend/pkg/db/migrations/sqlite` and are applied automatically by the SQLite package.

## Notes

The project deliberately uses only the permitted Go dependencies: the standard library, Gorilla WebSocket, golang-migrate, mattn/go-sqlite3 and bcrypt. UUID-shaped identifiers are generated with the standard library so no additional dependency is required.
