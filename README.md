# WYD (What are you doing?) Media Tracker

A containerized web application for tracking personal media consumption including books, video games, and future media types. Built with Go backend and designed for React frontend.

## Features

- **Passwordless Authentication**: Magic link and Google OAuth support
- **Book Tracking**: Track reading progress with ISBN lookup via Open Library API
- **Game Tracking**: Track gaming progress with Steam store integration
- **Dashboard**: View consumption history with time-based and type-based filtering
- **External Integrations**: Automatic metadata fetching from Open Library and Steam
- **Extensible Architecture**: Designed to support additional media types (comics, movies, TV shows)

## Architecture

- **Backend**: Go with PostgreSQL database
- **Frontend**: React with TypeScript (planned)
- **Deployment**: Docker containers with Docker Compose
- **External APIs**: Open Library (books), Steam Web API (games)

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.25+ (for development)

### Running with Docker Compose

1. Clone the repository:
```bash
git clone https://github.com/pop-dog/wyd.git
cd wyd
```

2. Copy and configure environment variables:
```bash
cp .env.example .env
# Edit .env with your configuration
```

3. Start the application:
```bash
docker-compose up -d
```

The application will be available at `http://localhost:8080`

### Development Setup

1. Install dependencies:
```bash
go mod download
```

2. Start PostgreSQL:
```bash
docker-compose up postgres -d
```

3. Set environment variables:
```bash
export DB_HOST=localhost
export DB_PASSWORD=postgres
export JWT_SECRET=your-secret-key
```

4. Run database migrations:
```bash
go run cmd/server/main.go
```

5. Run the server:
```bash
go run cmd/server/main.go
```

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `SERVER_PORT` | HTTP server port | `8080` |
| `SERVER_HOST` | HTTP server host | `0.0.0.0` |
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | PostgreSQL user | `postgres` |
| `DB_PASSWORD` | PostgreSQL password | *required* |
| `DB_NAME` | PostgreSQL database name | `wyd_tracker` |
| `JWT_SECRET` | JWT signing secret | *required* |
| `GOOGLE_CLIENT_ID` | Google OAuth client ID | |
| `GOOGLE_CLIENT_SECRET` | Google OAuth client secret | |
| `STEAM_API_KEY` | Steam Web API key | |
| `EMAIL_SMTP_HOST` | SMTP server for magic links | |
| `EMAIL_USERNAME` | SMTP username | |
| `EMAIL_PASSWORD` | SMTP password | |

### External API Setup

#### Google OAuth (Optional)
1. Create a project in [Google Cloud Console](https://console.cloud.google.com/)
2. Enable Google+ API
3. Create OAuth 2.0 credentials
4. Set `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`

#### Steam API (Optional)
1. Get a Steam Web API key from [Steam](https://steamcommunity.com/dev/apikey)
2. Set `STEAM_API_KEY`

#### Email Service (Required for magic links)
Configure SMTP settings for your email provider.

## API Endpoints

### Authentication
- `POST /auth/magic-link` - Request magic link
- `GET /auth/magic-link/verify` - Verify magic link
- `POST /auth/google` - Google OAuth callback
- `POST /auth/logout` - Logout

### Media Management
- `POST /api/books` - Create book entry
- `GET /api/books/:id` - Get book details
- `PUT /api/books/:id` - Update book
- `DELETE /api/books/:id` - Delete book
- `POST /api/games` - Create game entry
- `GET /api/games/:id` - Get game details
- `PUT /api/games/:id` - Update game
- `DELETE /api/games/:id` - Delete game

### Tracking
- `POST /api/tracking` - Create tracking entry
- `PUT /api/tracking/:id` - Update tracking entry
- `GET /api/dashboard` - Get user dashboard
- `GET /api/tracking/history` - Get tracking history

### External Integrations
- `GET /api/books/isbn/:isbn` - Lookup book by ISBN
- `POST /api/games/steam-url` - Extract game info from Steam URL

## Database Schema

The application uses PostgreSQL with the following main tables:

- `users` - User accounts
- `media_items` - Base media item information
- `books` - Book-specific attributes
- `games` - Game-specific attributes
- `tracking_entries` - User's media consumption tracking
- `magic_links` - Authentication tokens

## Development

### Project Structure

```
├── cmd/server/          # Application entry point
├── internal/
│   ├── config/         # Configuration management
│   ├── database/       # Database connection and migrations
│   ├── handlers/       # HTTP handlers (planned)
│   ├── models/         # Data models (planned)
│   ├── repository/     # Data access layer (planned)
│   ├── server/         # HTTP server setup
│   └── services/       # Business logic (planned)
├── migrations/         # Database migration files
├── pkg/               # Public packages (planned)
└── docker-compose.yml # Development environment
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/database
```

### Database Migrations

Migrations are automatically applied on application startup. Migration files are located in the `migrations/` directory.

To create a new migration:
1. Create `XXX_description.up.sql` and `XXX_description.down.sql` files
2. Restart the application to apply migrations

## Deployment

### Production Deployment

1. Build the Docker image:
```bash
docker build -t wyd-app .
```

2. Deploy with production environment variables
3. Ensure PostgreSQL is available
4. Configure reverse proxy (nginx/traefik) for HTTPS

### Health Checks

The application includes health check endpoints:
- Database connectivity is verified on startup
- Docker Compose includes health checks for all services

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass
6. Submit a pull request

### Code Style

- Follow Go standard formatting (`go fmt`)
- Use meaningful variable and function names
- Include comments for exported functions
- Maintain minimum 80% test coverage

## Roadmap

- [ ] Complete authentication system implementation
- [ ] Add React frontend
- [ ] Implement media management APIs
- [ ] Add dashboard and filtering
- [ ] Support for comics, movies, and TV shows
- [ ] Mobile-responsive design
- [ ] Advanced analytics and statistics
- [ ] Import/export functionality
- [ ] Social features (sharing, recommendations)

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For questions or issues, please open an issue on GitHub or contact the maintainers.

---

**WYD** - Keep track of what you're doing! 📚🎮