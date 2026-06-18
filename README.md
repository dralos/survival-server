# Survival Server - Kubernetes-Ready MMO Backend

A scalable multiplayer game server built in Go, designed to run on Kubernetes with PostgreSQL backend.

## 🏗️ Project Structure

```
survival-server/
├── cmd/server/                 # Application entry point
│   └── main.go                # Server bootstrap
├── internal/                  # Private packages (not importable by other projects)
│   ├── config/               # Configuration management
│   ├── database/             # Data persistence layer (PostgreSQL, queries)
│   ├── game/                 # Pure game logic (collision, harvest, etc)
│   └── server/               # WebSocket, HTTP handlers, connection management
├── world/                    # Chunk management & world state
│   ├── chunk_manager.go      # Chunk loading and caching
│   └── protocol.go           # Network protocol definitions
├── migrations/               # Database schema migrations
├── docker/                   # Docker configuration
│   ├── Dockerfile           # Multi-stage build
│   └── docker-compose.yml   # Local development environment
├── k8s/                      # Kubernetes manifests
│   └── deployment.yaml      # StatefulSet, Services, ConfigMap, HPA
├── scripts/                  # DevOps & utility scripts
│   └── k8s-deploy.sh       # Kubernetes deployment script
├── tests/                    # Test suite
│   └── *_test.go            # Unit & integration tests
├── config/                   # Configuration files
│   └── config.yaml          # Server configuration
└── go.mod                    # Go module definition
```

## 🎮 Architecture

### Layers

1. **Game Logic** (`internal/game/`)
   - Pure, reusable game mechanics
   - No network or database dependencies
   - Collision detection, harvest validation, movement
   - Unit testable

2. **Server** (`internal/server/`)
   - WebSocket connection management
   - Message routing from Godot clients
   - Broadcasting world state
   - Logging and error handling

3. **World** (`world/`)
   - Chunk management (lazy loading)
   - Object state tracking
   - Spatial optimization

4. **Database** (`internal/database/`)
   - PostgreSQL integration
   - Player persistence
   - Harvest logging
   - Planned: caching layer with Redis

5. **Configuration** (`internal/config/`)
   - YAML-based config files
   - Environment variable overrides
   - Kubernetes ConfigMap friendly

## 🚀 Quick Start

### Local Development

```bash
# 1. Start services with Docker Compose
docker-compose -f docker/docker-compose.yml up

# 2. The server will be running on ws://localhost:8080

# 3. Verify health endpoint
curl http://localhost:8080/health
```

### Building

```bash
# Build the binary
go build -o bin/server ./cmd/server/main.go

# Run directly
./bin/server

# Or build with Docker
docker build -f docker/Dockerfile -t survival-server:latest .
docker run -p 8080:8080 survival-server:latest
```

## 🐳 Docker

**Local Development:**
```bash
cd docker
docker-compose up
```

**Production Build:**
```bash
# Build multi-stage image (optimized for Kubernetes)
docker build -f docker/Dockerfile -t your-registry/survival-server:v1.0 .
docker push your-registry/survival-server:v1.0
```

## ☸️ Kubernetes Deployment

**Prerequisites:**
- Kubernetes cluster (1.20+)
- kubectl configured
- Docker registry access

**Deploy:**
```bash
# One-command deploy with script
./scripts/k8s-deploy.sh

# Or manually
kubectl apply -f k8s/deployment.yaml
```

**Verify:**
```bash
# Check pods
kubectl get pods -n survival-game

# View logs
kubectl logs -f pod/survival-server-0 -n survival-game

# Check service
kubectl get svc -n survival-game
```

**Scale:**
```bash
# Scale to 5 replicas (StatefulSet)
kubectl scale statefulset survival-server --replicas=5 -n survival-game
```

## 📊 Game Protocol

### Client → Server

**Move Request:**
```json
{
  "dx": 0.5,
  "dy": -0.5,
  "x": 150.0,
  "y": 200.0,
  "action": "move"
}
```

**Harvest Request:**
```json
{
  "action": "harvest",
  "target_id": "tree_10_20"
}
```

**Chunk Request:**
```json
{
  "action": "chunk_request",
  "payload": "{\"x\": -1, \"y\": 1}"
}
```

### Server → Client

**World Update (Every 50ms):**
```json
{
  "type": "world_update",
  "payload": "{\"players\": {...}, \"objects\": {...}}"
}
```

**Chunk Data:**
```json
{
  "type": "chunk_data",
  "payload": "{\"cx\": -1, \"cy\": 1, \"tiles\": [...]}"
}
```

## 🗄️ Database

### Setup

PostgreSQL is required for production. Local dev uses Docker Compose.

**Connection:**
```
postgres://user:password@host:5432/survival
```

**Environment Variable:**
```bash
export DB_DSN="postgres://survival:password@localhost:5432/survival"
```

### Schema

Create migrations in `migrations/` folder. Run via:
```bash
# Using migrate tool
migrate -path ./migrations -database $DB_DSN up
```

Or use Go code at startup (see `internal/database/`).

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package
go test ./internal/game -v

# Run benchmarks
go test -bench=. ./tests
```

## 📝 Configuration

**File:** `config/config.yaml`

```yaml
server:
  port: 8080
  host: 0.0.0.0
  maxPlayers: 1000
  tickRate: 20  # Updates per second

database:
  dsn: "postgres://localhost/survival"
  maxConnections: 50
  autoMigrate: true

world:
  chunksFolder: "./data/chunks"
  saveInterval: "30s"

logging:
  level: info
  format: json
```

**Environment Overrides:**
- `GAME_PORT` → server.port
- `DB_DSN` → database.dsn
- `CHUNKS_FOLDER` → world.chunksFolder

## 📚 Folder-by-Folder Guide

Each folder has an `INSTRUCTIONS.txt` file explaining:
- **Purpose** of the folder
- **Files to create** with examples
- **Best practices** for that layer
- **Dependencies** between modules

Example: `cat internal/game/INSTRUCTIONS.txt`

## 🔄 Development Workflow

### Adding a New Feature

1. **Game Logic** → Add to `internal/game/` (testable, no side effects)
2. **Handler** → Add to `internal/server/handlers.go` (routing & validation)
3. **Database** → Add query to `internal/database/` if persistence needed
4. **Tests** → Add tests in `tests/` or alongside source
5. **Deploy** → Push image and re-run k8s-deploy.sh

### Example: Adding New Resource Type

1. Add constants to `internal/game/types.go`
2. Update `PerformHarvest()` in `internal/game/harvest.go`
3. Update handler in `internal/server/handlers.go`
4. Add migration in `migrations/`
5. Write test in `tests/game_logic_test.go`

## 🔒 Security Notes

- WebSocket CheckOrigin set to allow all (develop → update for production)
- Secrets should use Kubernetes Secrets, not ConfigMaps
- Database passwords via environment variables or Secret mounts
- Use TLS/SSL for public deployments (`wss://` not `ws://`)

## 📈 Scaling Considerations

### Single Replica Issues
- All players run on one server
- No load distribution
- Poor utilization of multi-core

### Multiple Replicas (Kubernetes)
- ✅ Load balanced across pods
- ⚠️ Shared game state needed (use Database + Redis)
- ⚠️ Player connections may route to different pods (sticky sessions)

**Recommended Setup:**
- 2-10 replicas based on CPU/memory
- PostgreSQL for authoritative state
- Redis for session caching
- Shared chunk data volume

## 🐛 Debugging

### Enable Debug Logging
```bash
LOG_LEVEL=debug ./bin/server
```

### Watch Server Logs (K8s)
```bash
kubectl logs -f pod/survival-server-0 -n survival-game --tail=50
```

### Port Forward to Local
```bash
kubectl port-forward svc/survival-server-lb 8080:8080 -n survival-game
```

## 📋 Next Steps

- [ ] Implement Database layer (`internal/database/models.go`)
- [ ] Add Redis integration for caching
- [ ] Create migrations for player & object tables
- [ ] Implement session persistence (reconnect support)
- [ ] Add inventory system (more items per player)
- [ ] Implement NPC/mob system
- [ ] Add crafting mechanics
- [ ] Set up CI/CD (GitHub Actions / GitLab CI)
- [ ] Create monitoring dashboards (Prometheus)
- [ ] Load testing with k6 or Locust

## 🤝 Contributing

1. Follow Go conventions (CamelCase, error handling)
2. Keep game logic pure (testable)
3. Add tests for new features
4. Update INSTRUCTIONS.txt if creating new modules
5. Format code: `go fmt ./...`
6. Lint: `golangci-lint run`

## 📞 Support

For issues:
1. Check `/internal/*/INSTRUCTIONS.txt` for module-specific guidance
2. Run tests: `go test ./...`
3. Check Docker logs: `docker-compose logs server`
4. Review Kubernetes events: `kubectl describe pod survival-server-0 -n survival-game`

---

**Ready to scale your MMO? Deploy on Kubernetes! 🚀**
