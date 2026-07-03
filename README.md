# DevBoard API

The Go (Gin) REST API powering **[DevBoard](https://github.com/phiwakonkem/DevBoard)** — serves and manages Kanban task data with full CRUD and status-move operations.

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square&logo=go&logoColor=white) ![Gin](https://img.shields.io/badge/Gin-Framework-008ECF?style=flat-square)

## Endpoints

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/api/tasks` | List all tasks |
| `POST` | `/api/tasks` | Create a task (`title`, `description`, `priority`, `status`) |
| `PATCH` | `/api/tasks/:id/move` | Update a task's status |
| `DELETE` | `/api/tasks/:id` | Delete a task |

Tasks currently live in memory (seeded with sample data on startup) — no database is wired up yet.

## Tech Stack

Go 1.26 · Gin · CORS middleware (allows `localhost:5173` and `localhost:4200`) · UUID generation

## Getting Started

### Prerequisites

- [Go 1.26+](https://go.dev/dl/)

### 1. Clone the repository

```bash
git clone https://github.com/phiwakonkem/DevBoard-API.git
cd DevBoard-API
```

### 2. Install dependencies

```bash
go mod download
```

### 3. Run the server

```bash
go run main.go
```

The API starts on `http://localhost:8080`.

## Pairs With

- Frontend: **[DevBoard](https://github.com/phiwakonkem/DevBoard)**

## Roadmap

- [ ] Persist tasks to a real database (PostgreSQL or MongoDB) instead of in-memory storage
- [ ] Add task editing and reordering endpoints

## Author

**Phiwakonke Mthethwa**
Full-Stack Developer, Centurion, South Africa
GitHub: [@phiwakonkem](https://github.com/phiwakonkem) · LinkedIn: [phiwakonke-mthethwa](https://www.linkedin.com/in/phiwakonke-mthethwa-97aa74331) · Email: phiwakonkem@gmail.com
