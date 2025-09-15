# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go-based goal tracking and learning management application (目標・学習管理アプリ) designed for Discord communities. The app allows users to record their learning activities, track time spent on goals, and visualize their progress.

**Current Status**: Planning phase - only requirements documentation exists (Document.md)

## Planned Architecture

### Project Structure (from Document.md)
```
/go-record-app-claude
├── cmd/
│   └── server/         # main.go (entry point)
│       └── main.go
├── internal/
│   ├── handler/        # HTTP handlers (routing, HTML rendering)
│   ├── service/        # Business logic (validation, calculations)
│   ├── repository/     # Database operations (SQL/ORM calls)
│   └── model/          # Entity definitions (Goal, StudyRecord)
├── templates/          # HTML templates
│   ├── layout.html     # Common layout
│   ├── goal_list.html
│   ├── goal_detail.html
│   └── ...
├── static/             # Static files (JS/CSS)
│   ├── js/
│   │   └── script.js
│   └── css/
│       └── style.css
├── db/
│   └── migrations/
│   └── seeds/
├── go.mod
└── README.md
```

### Data Models
- **Goal**: id, title, description, user_id, status (Not started/Active goals/Completed goals), target_date, created_at, updated_at
- **StudyRecord**: id, goal_id, content, duration_minutes, recorded_at
- **User**: (future) id, name, email, created_at

### Technology Stack
- **Backend**: Go with PostgreSQL database
- **Frontend**: HTML templates with Tailwind CSS and vanilla JavaScript
- **Deployment**: Render.com (free tier with auto-sleep)
- **Future considerations**: React/Vue SPA, Discord Bot integration

## Core Features
1. **Goal Management**: Register, edit, delete goals with status tracking
2. **Study Recording**: Log learning activities with duration in minutes
3. **Time Tracking**: Calculate and display cumulative study time per goal
4. **Progress Visualization**: View study records and statistics
5. **Timer Function**: (optional) Automatic time recording

## User Interface Screens
1. Goal list (with status categories)
2. Goal creation/editing forms
3. Goal details with linked study records
4. Study record creation/editing forms
5. Cumulative statistics view (future)

## Development Commands

**Note**: This project is currently in planning phase. Once development begins, typical Go commands would be:
- `go run cmd/server/main.go` - Run the application
- `go build -o bin/server cmd/server/main.go` - Build binary
- `go test ./...` - Run tests
- `go mod tidy` - Clean up dependencies

## Development Approach (from Document.md)
1. Create minimal frontend/backend foundation
2. Set up database schema and migrations
3. Implement basic CRUD operations for goals
4. Add study record functionality
5. Build user interface templates

## Notes for Future Development
- Keep costs low with free/cheap hosting (Render.com)
- Start simple, design for scalability
- Consider Discord integration for future versions
- Use migration tools like goose or golang-migrate for database schema
- Implement safe deletion with confirmation dialogs
