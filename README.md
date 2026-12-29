# Pix2Prompt Backend (Go + Gin + GORM + MySQL)

REST API and local screenshot storage service for **Pix2Prompt**.

## Stack
- Go (`net/http` + `gin-gonic/gin`)
- GORM (`gorm.io/gorm` + `gorm.io/driver/mysql`)
- MySQL 8.x (`pix2prompt` database, auto-created and auto-migrated on startup)

## Configuration (`.env`)
Copy `.env.example` to `.env` and adjust credentials if needed:

```ini
APP_PORT=8080
GIN_MODE=release
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASS=
DB_NAME=pix2prompt
ADMIN_API_KEY=pix2prompt-admin
UPLOAD_DIR=./storage/uploads
CORS_ORIGINS=http://localhost:5173,http://127.0.0.1:5173,http://localhost:4173,http://127.0.0.1:4173
```

## Run
```powershell
go run ./cmd/server
```
Or compile and run the binary:
```powershell
go build -o bin/pix2prompt-server.exe ./cmd/server
.\bin\pix2prompt-server.exe
```

## Core API Endpoints (`/api/v1`)
- `GET /api/v1/health`: Server health probe
- `GET /api/v1/categories`: Active 3D category portals (`?include_inactive=true` for admin)
- `GET /api/v1/categories/:slug`: Single category portal metadata
- `GET /api/v1/inspirations`: Paginated references supporting `?category=`, `?q=`, `?tag=` (`AND` logic), `?slugs=`, and `?status=`
- `GET /api/v1/inspirations/:slug`: Reference detail with ordered screenshots, verbatim prompts, and tags
- `GET /api/v1/tags`: Tag directory with usage counts
- `GET /api/v1/admin/verify`: Verifies `X-Admin-Key` header
- `POST /api/v1/uploads`: Multipart screenshot upload (`image/png`, `image/jpeg`, `image/webp` up to 5 MB)
- `POST|PUT|DELETE /api/v1/categories` & `/api/v1/inspirations`: Protected by `X-Admin-Key`
