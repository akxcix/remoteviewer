# Remote Counter

A simple real-time counter app with a controller to increment counters and a viewer that displays them live.

## Architecture

- **Backend**: Go server with REST API + WebSocket for real-time sync
- **Frontend**: Static HTML/CSS/JS pages (served by Go)

## Running the App

```bash
cd backend
go mod tidy
go run main.go
```

Then open in your browser:

- **Home**: http://localhost:8080
- **Controller**: http://localhost:8080/controller.html - Add and increment counters
- **Viewer**: http://localhost:8080/viewer.html - Watch counters update in real-time

## API Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/counters` | GET | Get all counters |
| `/api/increment` | POST | Increment a counter (body: `{"label": "name"}`) |
| `/ws` | WebSocket | Real-time counter updates |

