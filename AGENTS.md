# AGENTS.md

## 1. Project Overview

Origo is a course platform supporting course creation, chapters,
video lectures, downloadable notes, and student progress tracking.

The application consists of a Go backend built on PocketBase and
a React single-page application served from the same binary in
production.

Prioritize simplicity, maintainability, security, and consistency
with the existing architecture.

## 2. Technology Stack

| Layer | Technology |
|---|---|
| Backend | Go, PocketBase |
| Database | SQLite through PocketBase |
| Frontend | React, JavaScript, Vite |
| Styling | Tailwind CSS, daisyUI |
| Routing | React Router |
| Authentication | PocketBase auth records, HttpOnly cookies |
| Deployment | Docker, Fly.io |

Refer to `backend/go.mod` and `web/package.json` for dependency
versions.

## 3. Project Structure

```text
.
├── backend/
│   ├── server/
│   │   └── main.go
│   ├── internal/
│   │   ├── apis/
│   │   ├── apperr/
│   │   ├── auth/
│   │   ├── chapter/
│   │   ├── course/
│   │   ├── db/
│   │   │   ├── collections/
│   │   │   └── migrations/
│   │   ├── health/
│   │   ├── middleware/
│   │   ├── note/
│   │   ├── router/
│   │   ├── user/
│   │   └── video/
│   ├── testdata/
│   ├── go.mod
│   └── go.sum
├── web/
│   ├── src/
│   │   ├── components/
│   │   ├── context/
│   │   ├── hooks/
│   │   ├── layouts/
│   │   ├── pages/
│   │   ├── services/
│   │   └── App.jsx
│   └── package.json
├── Dockerfile
├── Makefile
├── fly.toml
└── AGENTS.md
```

The Go module root is `backend/`.
The frontend application root is `web/`.

## 4. Development Commands

Run commands from the repository root unless specified otherwise.

| Task | Command |
|---|---|
| Start backend | `make run` |
| Start backend with email authentication | `make run AUTH_MODE=email` |
| Start frontend | `cd web && npm run dev` |
| Build backend | `make build` |
| Build frontend | `cd web && npm run build` |
| Run production build locally | `make run-prod` |
| Run backend tests | `make test` |
| Run Go tests directly | `cd backend && go test ./...` |
| Run frontend lint | `cd web && npm run lint` |
| Deploy | `make deploy` |

### Development notes

- The backend runs on port `8090` during development.
- Vite proxies API requests to the backend.
- Build the frontend before running `make run-prod`.
- The backend binary is generated at `backend/bin/origo_server`.
- Root `.env` variables are loaded through Makefile targets.
- Direct binary execution requires environment variables to be
  exported separately.
- `make clean-db` deletes local database data.
- `make deploy` runs backend tests before deploying to Fly.io.

Never delete databases, reset persistent storage, or deploy unless
explicitly requested.

## 5. General Development Principles

- Follow existing project conventions.
- Read the relevant implementation before making changes.
- Keep changes focused on the requested feature or fix.
- Prefer simple solutions with clear responsibilities.
- Reuse existing utilities and abstractions where appropriate.
- Avoid unnecessary dependencies.
- Avoid speculative abstractions for hypothetical future features.
- Preserve existing functionality and API compatibility.
- Avoid unrelated refactoring.
- Keep functions focused and reasonably small.
- Use descriptive names.
- Document non-obvious business rules and design decisions.
- Never silently discard errors that affect application behavior.
- Never include secrets, credentials, or private data in source code.
- Update relevant documentation when architecture or setup changes.

## 6. Backend Architecture

The backend follows a feature-based package structure.

Each resource lives under:

```text
backend/internal/<resource>/
```

### Standard resource structure

```text
<resource>/
├── dto.go
├── handler.go
├── service.go
├── helper.go
├── router.go
└── service_test.go
```

Create files according to the needs of the feature.
Empty placeholder files are unnecessary.

### File responsibilities

| File | Responsibility |
|---|---|
| `dto.go` | Request and response structures |
| `handler.go` | HTTP request parsing, validation and responses |
| `service.go` | Business logic, authorization and database operations |
| `helper.go` | Resource-specific helpers and reusable checks |
| `router.go` | Route definitions and middleware |
| `*_test.go` | Unit and integration tests |

### Request flow

```text
HTTP Request
    ↓
Router / Middleware
    ↓
Handler
    ↓
Service
    ↓
PocketBase
    ↓
Response DTO
```

### Handlers

Handlers should:

- Parse request bodies, query parameters and path parameters.
- Validate request structure and required fields.
- Retrieve authenticated users from the request context.
- Call service methods.
- Map application errors to HTTP responses.
- Return explicit response DTOs.

Keep database queries and substantial business logic in services.

### Services

Services should:

- Implement business rules.
- Validate resource existence and relationships.
- Enforce ownership and access permissions.
- Perform PocketBase queries and writes.
- Return domain results and application errors.
- Use transactions when multiple writes must succeed together.

Use the transaction-specific app instance for all database
operations inside a transaction.

### Helpers

Helpers should contain focused, reusable functionality such as:

- Validation
- DTO conversion
- File validation
- Ownership checks
- Access checks
- Resource-specific formatting

Keep helpers within their resource package until multiple resources
need the same functionality.

Extract shared business rules into a dedicated package when
duplication creates consistency or maintenance problems.

Avoid circular package dependencies.

### Dependency wiring

- Construct services and handlers in `backend/server/main.go`.
- Register resource routers in
  `backend/internal/router/router.go`.
- Follow the existing dependency injection pattern.
- Avoid introducing global mutable application state.

## 7. API Conventions

Application endpoints use the following prefix:

```text
/api/v1
```

### HTTP methods

| Method | Purpose |
|---|---|
| `GET` | Retrieve resources |
| `POST` | Create resources or perform actions |
| `PATCH` | Partially update resources |
| `PUT` | Replace resources or perform idempotent updates |
| `DELETE` | Delete resources |

### Route conventions

Use plural resource names and descriptive path parameters.

Examples:

```text
GET    /api/v1/courses
GET    /api/v1/courses/{courseId}
POST   /api/v1/courses
PATCH  /api/v1/courses/{courseId}
DELETE /api/v1/courses/{courseId}

GET    /api/v1/videos/{videoId}/content
GET    /api/v1/notes/{noteId}/content
```

Use nested routes when the parent resource provides necessary
context.

### Response conventions

- Return explicit DTOs.
- Use camelCase JSON field names.
- Preserve existing response contracts.
- Return appropriate HTTP status codes.
- Avoid exposing complete PocketBase records.
- Never expose passwords, authentication tokens, internal storage
  paths, or sensitive record fields through response DTOs.
- Introduce pagination for potentially large result sets.
- Validate filtering and sorting parameters.

## 8. Error Handling

Use the existing application error system:

```text
backend/internal/apperr/
backend/internal/apis/
```

Handlers should map errors using:

```go
return apis.MapError(err)
```

Use existing application error sentinels whenever applicable.

The frontend expects errors compatible with PocketBase's error
response structure.

```json
{
  "message": "Validation failed",
  "data": {
    "email": {
      "message": "Invalid email address"
    }
  }
}
```

### Guidelines

- Preserve meaningful validation messages.
- Keep error responses consistent across resources.
- Wrap internal errors with useful context where appropriate.
- Avoid leaking database details or stack traces to clients.
- Log unexpected internal errors without exposing sensitive data.
- Avoid panics and fatal exits during normal request processing.

## 9. Database and Collections

PocketBase collection definitions are located in:

```text
backend/internal/db/collections/
```

Migration definitions are located in:

```text
backend/internal/db/migrations/
```

### Collection conventions

- Follow existing collection naming conventions.
- Use explicit field types and validation constraints.
- Use relation fields for relationships between collections.
- Follow existing camelCase relation field conventions.
- Add indexes for frequently queried fields when justified.
- Define deletion and cascade behavior deliberately.
- Keep direct PocketBase collection access locked.

Application-managed collections should use:

```go
collection.ListRule = nil
collection.ViewRule = nil
collection.CreateRule = nil
collection.UpdateRule = nil
collection.DeleteRule = nil
```

In PocketBase, a nil rule restricts access to superusers.
An empty rule allows public access.

Use custom `/api/v1` endpoints for application operations.

### Built-in users collection

PocketBase creates the `users` collection automatically.

- Configure the existing collection.
- Avoid creating a second users collection.
- Preserve PocketBase's built-in authentication fields.
- Keep direct registration and authentication locked when using
  the application's custom authentication flow.
- Do not delete the built-in users collection during rollback.

### Migration strategy

During early development, initial collection definitions may be
updated when the database is explicitly disposable and will be
recreated.

Once a database has been deployed and its data must be preserved:

1. Add a new migration for every schema change.
2. Leave previously applied migrations unchanged, including
   `initial_schema.go`.
3. Ensure migrations execute in the correct dependency order.
4. Preserve existing records and uploaded files.
5. Provide rollback logic where practical and safe.
6. Document irreversible changes.
7. Verify both fresh installation and existing database upgrades.

PocketBase tracks applied migrations by filename. Editing an
already applied migration does not rerun it.

When adding a new collection, ensure it is created exactly once
during a fresh installation.

Avoid dropping and recreating collections to perform ordinary
schema updates.

## 10. Authentication and Authorization

Authentication implementation:

```text
backend/internal/auth/
```

### Authentication modes

| Mode | Behavior |
|---|---|
| `password` | Password-based authentication |
| `email` | Password authentication with email verification and recovery |

The default authentication mode is `password`.

### Session management

The application uses an HttpOnly session cookie:

```text
origo_session
```

Cookie handling is implemented in:

```text
backend/internal/auth/cookie.go
```

### Authentication rules

- Use the existing cookie-based authentication flow.
- Avoid storing authentication tokens in localStorage or
  sessionStorage.
- Keep authentication credentials out of frontend JavaScript.
- Use authenticated request context for the acting user's identity.
- Use `apis.RequireAuth("users")` on authenticated routes.
- Respect the configured authentication mode.
- Verify email requirements on the backend when email mode is enabled.
- Consider PocketBase's default authentication middleware when
  changing session handling.

### Authorization rules

Authentication and authorization are separate responsibilities.

Every restricted operation must verify the relevant permissions,
including:

- Resource ownership
- Course access
- Enrollment or subscription requirements
- Parent-child resource relationships
- Permission to modify or delete records

Never trust ownership identifiers supplied by the client.

Frontend route guards provide navigation and user experience.
The backend remains responsible for authorization.

## 11. Course Access and Business Rules

Course access decisions must remain consistent across course
metadata, videos, notes, and future learning resources.

Current access logic exists in:

| File | Function |
|---|---|
| `backend/internal/course/helper.go` | `canAccessCourse` |
| `backend/internal/video/helper.go` | `canAccessCourse` |
| `backend/internal/note/helper.go` | `canAccessNote` |

Review all three locations when changing access rules.

Paid-course functionality is currently incomplete. Existing access
checks reject paid content, and the subscriptions collection does
not provide a complete payment or enrollment flow.

When implementing paid courses or enrollment:

- Centralize shared access decisions.
- Preserve course-owner access where appropriate.
- Validate enrollment and subscription status on the backend.
- Apply the same access policy to related course resources.
- Test both authorized and unauthorized access.
- Avoid duplicating access logic in additional resource packages.

## 12. File Handling

PocketBase provides the underlying file storage.

### Public files

Use PocketBase's direct file endpoint for public thumbnails.

```text
/api/files/{collection}/{recordId}/{filename}
```

Examples:

- Course thumbnails
- Video thumbnails

### Restricted files

Course videos and notes must use authenticated content endpoints.

```text
GET /api/v1/videos/{videoId}/content
GET /api/v1/notes/{noteId}/content
```

Restricted file fields should have:

```go
Protected: true
```

This applies to:

- `videos.video`
- `notes.note`

PocketBase collection rules alone do not protect unprotected
file fields.

### File handling rules

- Authenticate requests for restricted content.
- Verify resource access before serving file contents.
- Keep stored filenames and direct storage URLs out of metadata
  responses.
- Validate file size, extension and content type.
- Use PocketBase's filesystem abstraction.
- Close filesystem resources after use.
- Preserve browser playback and download functionality.
- Avoid unnecessarily loading large files into backend memory.
- Consider streaming and range request support for large media.

## 13. Frontend Architecture

Frontend code lives in:

```text
web/src/
```

### Directory responsibilities

| Directory | Responsibility |
|---|---|
| `components/` | Reusable UI components |
| `pages/` | Route-level views |
| `layouts/` | Shared page structures |
| `services/` | API communication |
| `context/` | Shared application state |
| `hooks/` | Reusable stateful behavior |

### Component conventions

- Use functional React components.
- Follow existing JavaScript and JSX conventions.
- Keep components focused on presentation and interaction.
- Extract repeated UI into reusable components.
- Extract reusable stateful behavior into custom hooks.
- Keep state local unless multiple components require it.
- Avoid unnecessary global state.
- Handle loading, empty, error and success states.
- Preserve responsive layouts.
- Use semantic HTML and accessible controls.

### Routing

Routes are registered in:

```text
web/src/App.jsx
```

Import routing APIs from:

```jsx
import { Navigate, Link, useNavigate } from "react-router";
```

Follow the existing React Router conventions.

### Styling

Use Tailwind CSS and daisyUI.

- Reuse existing components and design patterns.
- Prefer theme-aware colors.
- Maintain consistent spacing and typography.
- Avoid introducing additional UI frameworks.
- Preserve mobile and desktop usability.

## 14. Frontend API Communication

API services live in:

```text
web/src/services/
```

The shared API client is:

```text
web/src/services/apiClient.jsx
```

### Guidelines

- Use relative `/api/v1` URLs.
- Keep API requests in service modules.
- Reuse the existing API client for JSON requests.
- Follow existing binary-content services for file responses.
- Preserve cookie-based authentication.
- Handle API errors consistently.
- Avoid hardcoding backend hosts or deployment domains.
- Revoke temporary object URLs when they are no longer needed.

### Authentication context

Authentication state is managed in:

```text
web/src/context/AuthContext.jsx
```

Access authentication values through destructuring.

```jsx
const { user, status, emailAuth, login, logout } = useAuth();
```

Use the `emailAuth` boolean when deciding whether email-specific
pages should be accessible.

The object returned by `useAuth()` is always truthy.

## 15. Environment Configuration

| Variable | Purpose | Default |
|---|---|---|
| `AUTH_MODE` | Authentication mode | `password` |
| `APP_ENV` | Application environment | Unset |
| `DATA_DIR` | PocketBase persistent storage | `pb_data` beside executable |
| `CORS_ALLOWED_ORIGINS` | Comma-separated allowed origins | `http://localhost:5173` |

### Email configuration

Email authentication requires:

```text
SMTP_HOST
SMTP_PORT
SMTP_USERNAME
SMTP_PASSWORD
SMTP_SENDER_ADDRESS
```

### Production configuration

- Set `APP_ENV=production` for HTTPS deployments to enable
  secure session cookies.
- Configure allowed origins explicitly when using separate
  frontend and backend origins.
- Store sensitive configuration in environment variables or
  deployment secrets.
- Never commit real credentials.
- Document new environment variables and their defaults.
- Validate required configuration during application startup.

## 16. Testing and Verification

### Backend

Run:

```bash
make test
```

Or:

```bash
cd backend
go test ./...
```

Run individual tests with:

```bash
go test ./internal/<resource> -run TestName -v
```

### Test database

Some existing tests use PocketBase's test application helper:

```go
tests.NewTestApp("../../testdata/pb_data")
```

The committed test snapshot is located at:

```text
backend/testdata/pb_data/
```

Treat this snapshot as disposable test infrastructure.

Older snapshots contain outdated collection definitions, missing
fields, obsolete relationships and permissive access rules.

Known historical differences include:

- Missing course price and thumbnail fields
- Missing video progress collection
- `videos.chapter` instead of `videos.chapterId`
- URL fields instead of uploaded file fields
- Outdated collection access rules

Verify the snapshot before relying on it.

Prefer isolated test databases initialized from current migrations
when implementing new schema and authorization tests.

Never populate fixtures with production data or real credentials.

### Test coverage

Existing test coverage is limited.

A passing `make test` does not establish that application behavior
is correct.

For new features and bug fixes, prioritize meaningful assertions
covering applicable cases:

- Successful operations
- Invalid input
- Missing resources
- Unauthorized requests
- Forbidden operations
- Resource ownership
- Database consistency
- Business rule enforcement
- Regression scenarios

Tests should verify expected outcomes rather than only logging
responses or errors.

### Frontend

Run:

```bash
cd web
npm run lint
npm run build
```

The frontend currently has no dedicated automated test runner.

Compare lint failures against the existing baseline and avoid
introducing new violations.

Manually verify affected user flows when automated coverage is
unavailable.

## 17. Deployment

### Docker

- Build Docker images from the repository root.
- Preserve the existing multi-stage build approach.
- Build the frontend before packaging the production application.
- Keep persistent PocketBase data outside the application image.

### Fly.io

Deployment configuration is located in:

```text
fly.toml
```

Production storage uses:

```text
/data
```

The application exposes a custom health endpoint:

```text
/health
```

PocketBase also provides its own built-in health endpoint:

```text
/api/health
```

Fly.io uses the PocketBase health endpoint.

### Deployment rules

- Verify required environment variables.
- Verify persistent storage configuration.
- Review pending migrations before deployment.
- Preserve existing database records and uploads.
- Back up persistent data before destructive migrations.
- Verify application health after deployment.
- Never assume redeploying an application recreates its database.

## 18. Adding a New Feature

Use the following workflow for new features.

### Step 1 — Understand existing behavior

- Read related packages, routes and components.
- Identify existing functionality that can be reused.
- Understand affected business rules and permissions.
- Identify compatibility requirements.

### Step 2 — Define the feature contract

Determine the applicable:

- Data model
- Resource relationships
- API endpoints
- Request and response DTOs
- Validation requirements
- Authentication and authorization rules
- Error cases

### Step 3 — Implement database changes

When necessary:

- Define new collections or fields.
- Add appropriate constraints and indexes.
- Create a migration.
- Preserve existing data.
- Verify collection access rules.

### Step 4 — Implement backend functionality

- Define DTOs.
- Implement service methods.
- Add validation and authorization.
- Implement handlers.
- Register routes.
- Wire dependencies.
- Add meaningful tests.

### Step 5 — Implement frontend functionality

- Add API service methods.
- Create or extend components and pages.
- Register routes where necessary.
- Handle loading and error states.
- Integrate authentication and permissions.
- Verify responsive behavior.

### Step 6 — Verify and document

- Format changed code.
- Run relevant tests.
- Verify builds.
- Check affected user flows.
- Update documentation and configuration examples.
- Report remaining limitations or required migration steps.

Apply only the steps relevant to the requested feature.

## 19. Code Quality Checklist

Before completing a change, verify applicable items:

- [ ] The requested functionality is implemented.
- [ ] Existing architecture and naming conventions are respected.
- [ ] Changes remain within the requested scope.
- [ ] Authentication and authorization are enforced.
- [ ] Input validation is implemented.
- [ ] Errors are handled consistently.
- [ ] Existing data is preserved.
- [ ] Schema changes include the required migrations.
- [ ] Sensitive information is not exposed.
- [ ] API contracts remain compatible.
- [ ] Relevant tests pass.
- [ ] Changed Go files are formatted with gofmt.
- [ ] Frontend changes build successfully.
- [ ] No new lint violations are introduced.
- [ ] Relevant documentation is updated.

Clearly report any checks that could not be completed.
