# Shared decisions

Decisions that affect both apps. The others are in [backend decisions](../back/decisions.md) and [frontend decisions](../front/decisions.md).

### One repository with both apps

The API and the web app live in `apps/` inside the same repository. A reviewer clones once, reads one README and starts both services with one command. A change that touches both sides, such as a new operation, fits in a single commit.

### The browser talks to a single origin

The web app calls relative paths such as `/api/v1/...` and never a full URL. In development, Vite forwards `/api` to the Go server. In Docker, nginx serves the web app and forwards `/api` to the API service. Because the browser never crosses origins, the API needs no CORS setup and the web app needs no variable with the API address.

### Make commands as the entry point

`make` lists every command, and each command calls a script in `scripts/`. `make dev` prints the links only after both apps answer, so a link on the screen always works. Running `make dev` again stops the instance that is already running and starts a new one, so it also works as a restart. `make docker` does the same for the Docker services. `make kill` stops everything these commands started, including processes left behind by a closed terminal, and never touches a program from outside the repository.

### Fixed and unusual ports

Locally the web app runs on 7340 and the API on 7341. In Docker the web app is published on 7342 and the API on 7343. Common ports like 3000, 5173 and 8080 are often taken by other local projects, and the separate Docker ports let both setups run at the same time. Vite runs with `strictPort`, so it stops with a clear message instead of moving to another port and making the printed link wrong.

### One image per service, joined by Docker Compose

The API and the web app are separate services, each with its own Dockerfile. `compose.yaml` builds both and runs them together, with the web app as the entry point. Each service can be rebuilt, restarted or scaled on its own, and the API never carries frontend code.

### main only receives checked code

Features are built on `dev`, and `make production` is the only way code reaches `main`. It runs every check, builds both Docker images, lists the commits, asks the person to type `release`, and then fast-forwards `main` to `dev`. Every commit on `main` has passed the checks, and nothing reaches it without someone confirming.

### Rules for AI agents live in AGENTS.md

`AGENTS.md` lists the product requirements next to the code rules. An agent reads both before working, so a request that goes against the brief is flagged before any code is written.

### Comments explain why, once

Each type or function gets at most one comment, placed above it, saying what it is for or why it was built that way. There are no comments inside function bodies. The comment on `NewRouter`, for example, explains the JSON 404 for unknown paths and the middleware order in one place. A reviewer finds the reasons next to the declaration, and comments do not go stale beside lines that changed.

### Object orientation where it helps

Things that hold state or dependencies are classes in TypeScript and structs with methods in Go. Inheritance, or embedding in Go, is used only when it removes real duplication. The details for each language are in the backend and frontend pages.
