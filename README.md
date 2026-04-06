# Fullstack Starter Kit

Go (Chi) API + Angular 21 + PrimeNG 21 + PostgreSQL + Redis + Traefik.

## Quick Start
```bash
cp backend/.env.example backend/.env
docker compose up -d
curl http://localhost:8000/api/health
curl http://localhost/health
```

## Structure
- `backend/` — Go Chi API server
- `frontend/` — Angular 21 + PrimeNG + Tailwind (same as kit-angular-ultima)
- `docker-compose.yml` — Full stack: API + Frontend + PG + Redis

## Development
```bash
# Backend
cd backend && go run ./cmd/server

# Frontend
cd frontend && npm install && npm start
```
