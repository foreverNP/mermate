Mermate
========

Generate and discuss system diagrams with AI. Mermate is a full‑stack app with:

- Go REST API with MongoDB and Redis
- Python gRPC AI proxy that calls LLM providers to produce Mermaid diagrams
- Vue 3 + TypeScript frontend (Pinia, Router, DaisyUI/Tailwind, Mermaid rendering)
- Docker Compose stack with Nginx and Grafana/Loki/Alloy for observability

---

Demos
-----

![Login and Chat Flow](docs/gifs/1.gif)

![Diagram Generation](docs/gifs/2.gif)

![Settings and Themes](docs/gifs/3.gif)

---

Project Structure
-----------------

```text
./
├─ be/
│  ├─ mermate/                # Go backend (REST API)
│  │  ├─ cmd/main.go          # App entry; wiring of repos, services, handlers
│  │  ├─ internal/
│  │  │  ├─ config/           # Env-based config loading
│  │  │  ├─ domain/           # Core domain models and errors
│  │  │  ├─ lib/              # logger, context helpers
│  │  │  ├─ repositories/     # Mongo and Redis repositories
│  │  │  ├─ services/         # Business logic (auth, user, chat, message, ai)
│  │  │  └─ transport/rest/   # Fiber server, routes, middleware, handlers
│  │  ├─ docs/                # Swagger artifacts (generated)
│  │  ├─ Dockerfile           # Backend container
│  │  └─ Makefile             # Swag gen, compose helpers
│  ├─ ai_proxy/               # Python gRPC AI service
│  │  ├─ app/                 # Service logic, providers
│  │  ├─ config/settings.py   # Env & system prompt
│  │  ├─ proto/               # gRPC proto and generated code
│  │  └─ server.py            # gRPC server entry
│  └─ deploy/                 # Docker Compose stack and configs
│     ├─ docker-compose.yaml  # Nginx, backend, ai_service, Mongo, Redis, Grafana, Loki, Alloy
│     └─ exmpl.env            # Example environment
├─ fe/                        # Vue 3 frontend
│  ├─ src/
│  │  ├─ components/          # Chat, Diagram, Editor, Settings, etc.
│  │  ├─ router/              # Routes + auth guard
│  │  ├─ stores/              # Pinia store
│  │  ├─ services/            # Axios client + API wrappers (OpenAPI generated)
│  │  └─ assets/              # Styles (Tailwind/DaisyUI)
│  └─ vite.config.ts
└─ docs/                      # Architecture and implementation documentation
```

---

Domain Overview
---------------

- Users authenticate and manage profile/settings.
- A User owns Chats.
- Chats contain Messages. A Message has user text and an AI‑generated diagram.
- The Go API calls the AI proxy over gRPC to transform prompts into:
  - description: brief textual summary
  - mermaid_diagram: valid Mermaid code

---

Backend (Go) Overview
---------------------

- Entry: `be/mermate/cmd/main.go` wires config, Mongo/Redis repos, services, handlers, middleware, and starts Fiber on `0.0.0.0:8080`.
- Routes (secured with bearer auth under `/api`):
  - Auth: `/auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout`
  - User: `/api/v1/user`, `/api/v1/user/settings`
  - Chats: `/api/v1/chats`
  - Messages: `/api/v1/chats/:chatId/messages`
- Repositories: Mongo for users, chats, messages, settings; Redis for tokens black list.
- Services: `auth`, `user`, `chat`, `message` (calls `ai`), `ai` (gRPC client to Python proxy).
- Swagger: available at `/swagger/*`.

Key env (subset):

- `APP_NAME`, `APP_PORT` (default 8080)
- `MONGO_*` (host, port, user, password, database, timeouts)
- `REDIS_ADDR`, `REDIS_PASSWORD`
- `AUTH_SECRET`, `AUTH_ACCESS_TOKEN_TTL`, `AUTH_REFRESH_TOKEN_TTL`
- `AI_SERVICE_ADDRESS` (e.g., `ai_service:50051`)

---

AI Proxy (Python) Overview
--------------------------

- gRPC service defined in `be/ai_proxy/proto/ai_service.proto`:
  - `rpc ProcessPrompt(PromptRequest) returns (DiagramResponse)`
- Entry: `be/ai_proxy/server.py` starts gRPC server on `AI_SERVICE_SERVER_PORT`.
- `app/services/service.py` selects provider/model (GitHub Models via Azure endpoint, or Google GenAI), calls, parses response into description + Mermaid, validates via mermaid.ink.
- Providers:
  - `app/providers/gh.py` (Azure AI Inference client to GitHub Models)
  - `app/providers/gg.py` (Google GenAI SDK)
- Env:
  - `AI_SERVICE_GH_ENDPOINT`, `AI_SERVICE_GH_API_KEY`
  - `AI_SERVICE_GG_API_KEY`
  - `AI_SERVICE_SERVER_PORT` (e.g., `50051`)

---

Frontend (Vue 3 + TS)
---------------------

- Entry: `fe/src/main.ts`; mounts Pinia and Router; registers `vue-mermaid-string`.
- Router: `fe/src/router/index.ts` with auth guard; routes:
  - `/login`
  - `/chat` (main app)
- Store: `fe/src/stores/main.ts` holds tokens, user, settings; initializes settings on app mount.
- Services: Axios client generated from OpenAPI (`fe/src/services/mermate_api`); wrappers for auth, user, chats, messages.
- UI: DaisyUI/Tailwind, CodeMirror for Mermaid editing, Mermaid rendering.

---

Running with Docker Compose
---------------------------

1. Copy env example and adjust secrets/keys:

```bash
cd be/deploy
cp exmpl.env .env
# Edit .env values (Mongo/Redis creds, AUTH_SECRET, AI provider keys)
```

2. Start the stack:

```bash
cd be/mermate
make run
```

- Nginx: `http://localhost` → routes to Go API at `APP_PORT` (default 8080)
- Swagger: `http://localhost/swagger/index.html`
- Grafana: `http://localhost:3000` (admin/admin by default in example)

3. Stop the stack:

```bash
cd be/mermate
make stop
```

---

Notes on Security & Auth
------------------------

- JWT-based auth with access/refresh tokens; refresh endpoint to rotate.
- Auth middleware protects `/api/*` routes; login/register are public.
- Passwords stored hashed (bcrypt) with configurable cost.

---

Observability
-------------

- Logs shipped via Grafana Alloy to Loki; view in Grafana.
- App and AI service write logs to mounted volumes consumed by Alloy.
