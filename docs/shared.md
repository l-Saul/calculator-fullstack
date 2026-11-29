# Shared decisions

Decisions that affect both apps. The others are in [back.md](back.md) and [front.md](front.md).

### One repository, two services

The API and the web app live in `apps/` in one repository, but each one has its own Dockerfile and image. `compose.yaml` runs them together, with the web app as the entry point. Each service can be built, restarted or scaled on its own.

### The browser talks to one origin

The web app always calls relative paths such as `/api/v1/add`. In development Vite forwards `/api` to the API, and in Docker nginx does the same. The browser never crosses origins, so the API needs no CORS setup and the web app needs no variable with the API address.

### Make as the entry point

`make install` checks the required tools and downloads every dependency, and `make dev` starts both apps with hot reload and prints the links once both answer. `make dev` also installs missing web dependencies, stops a previous run and clears leftover processes of this repository from its ports, so it works after a closed terminal or a `git pull`. Fixed, uncommon ports (7340 to 7343) avoid clashes with other local projects.

### Named functions and object orientation

Things with state or dependencies are structs with methods in Go and classes in TypeScript, and inheritance, through embedding in Go, is used only to remove real duplication. Go code has no anonymous functions, so middlewares are types and stack traces show readable names.

### Comments explain why, once

Each type or function has at most one comment, above it, saying what it is for or why it is built that way. There are no comments inside function bodies, so the reasons sit next to the declaration and do not go stale beside changed lines.

### Rules for AI agents

`AGENTS.md` lists the product requirements next to the code rules, so an AI agent reads both before working and flags a request that goes against the brief before any code is written.
