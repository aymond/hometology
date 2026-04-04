# ADR 0001: Decoupling Frontend and Backend

## Status
Accepted

## Context
The current application relies on HTMX and Go templates served by a single Go binary. While productive, this tightly couples the frontend presentation and backend data layers. The frontend and backend cannot be managed or deployed independently. Furthermore, project architectural rules explicitly forbid using NodeJS-based technologies.

## Decision
We will decouple the frontend and backend architectures:
1. The Go backend will be refactored to expose a standalone JSON Data API (REST) instead of returning HTML partials or full HTML pages.
2. The Go backend will implement CORS to securely allow cross-origin requests from the independent frontend application.
3. The frontend will be migrated to a standalone directory/project composed of pure HTML, Vanilla CSS, and Vanilla JavaScript, avoiding any Node.js dependencies (e.g., npm, Webpack, React toolchains).
4. Local deployment and orchestration will be separated: the Docker compose file will host the Go backend API, the database, and a standalone web server (e.g., Nginx) specifically for serving the decoupled static frontend.

## Consequences
- **Positive:** Absolute separation of concerns. The Go backend becomes a scalable, multi-client JSON API.
- **Negative:** We lose the simplicity of server-rendered partials using HTMX. The UI will require client-side DOM manipulation and state management in Vanilla JavaScript logic.
