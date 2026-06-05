# Notes App Specification

## Overview

A simple web-based notes application built with Go and Gin.

The primary goal of the project is to learn Go and the Gin framework through the development of a realistic but manageable application.

The application should start with minimal functionality and evolve incrementally while maintaining a clean architecture and clear separation of concerns.

---

# Goals

## Learning Goals

* Learn Go project structure and package organization.
* Learn Gin routing and request handling.
* Learn server-side rendering with Go templates.
* Learn dependency injection patterns in Go.
* Learn interface-based design.
* Learn database integration with MySQL.
* Learn testing fundamentals.

## Non-Goals

For the initial version:

* Single Page Applications (SPA)
* Frontend frameworks such as React or Vue
* Complex CSS frameworks
* Microservices
* Distributed architectures
* Cloud-specific integrations

---

# Technology Stack

## Backend

* Go
* Gin

## Frontend

* Go HTML templates
* Minimal CSS

The frontend should remain intentionally simple so that development effort is focused on the backend.

## Database

### Phase 1

In-memory storage.

### Phase 2

MySQL using Go's standard database libraries and SQL queries.

## Version Control

* Git

---

# Application Architecture

## High-Level Flow

HTTP Request

→ Gin Router

→ Handler

→ Service

→ Repository Interface

→ Repository Implementation

→ Storage

## Project Structure

The project should be organized into separate areas for:

* Application entrypoint
* Request handlers
* Business logic
* Data access
* Domain models
* Templates
* Static assets
* Database migrations

A suggested structure is:

```text
notes-app/
│
├── cmd/
│   └── server/
│       └── main.go
│
├── internal/
│   ├── handlers/
│   ├── services/
│   ├── repository/
│   └── models/
│
├── templates/
│   ├── layouts/
│   └── pages/
│
├── static/
│   └── css/
│
├── migrations/
│
└── README.md
```

The exact structure may evolve as the project grows.

---

# Domain Model

## Note

The Note domain object should contain:

* A unique identifier
* A title
* Note content
* Creation timestamp
* Last update timestamp

Additional fields may be added in future iterations as requirements evolve.

---

# Repository Layer

The repository layer is responsible for all data persistence operations.

Responsibilities include:

* Creating notes
* Retrieving individual notes
* Listing notes
* Updating notes
* Deleting notes

The rest of the application should depend on repository interfaces rather than concrete implementations.

## Repository Implementations

### Phase 1

In-memory storage implementation.

### Phase 2

MySQL-backed implementation.

Replacing the storage implementation should require minimal or no changes to handlers and services.

---

# Service Layer

The service layer is responsible for business logic.

Responsibilities include:

* Validation
* Application rules
* Coordination between components
* Future authorization and sharing logic

The service layer should not contain HTTP-specific code.

---

# Handler Layer

The handler layer is responsible for HTTP interactions.

Responsibilities include:

* Receiving requests
* Reading route parameters
* Reading form data
* Calling services
* Rendering templates
* Returning HTTP responses

The handler layer should not contain business logic.

---

# Routes

## Home

| Method | Path | Description                |
| ------ | ---- | -------------------------- |
| GET    | /    | Redirect to the notes list |

## Notes

| Method | Path              | Description                        |
| ------ | ----------------- | ---------------------------------- |
| GET    | /notes            | List notes                         |
| GET    | /notes/new        | Display note creation form         |
| POST   | /notes            | Create note                        |
| GET    | /notes/:id        | Display note details and edit form |
| POST   | /notes/:id        | Save note changes                  |
| POST   | /notes/:id/delete | Delete note                        |

The initial application should consist of three primary screens:

1. Notes list
2. Create note
3. Note details/edit page

---

# Templates

The application should use server-side rendered HTML templates.

Initially, the template set should include:

* A shared layout template
* A notes list page
* A note creation page
* A note details/edit page

Additional templates may be added as the application evolves.

---

# Error Handling

The application should define and use consistent domain-level errors.

Examples include:

* Note not found
* Validation failures
* Storage errors

Errors should be handled at the appropriate layer and translated into user-facing responses by the handler layer.

---

# Development Roadmap

## Milestone 1

Server Startup.

### Acceptance Criteria

* Gin server starts successfully.
* Application is accessible from a browser.

### Out of Scope

* Templates
* Notes functionality
* Data storage

---

## Milestone 2

Template Rendering.

### Acceptance Criteria

* HTML templates render correctly.
* Shared layout functionality is implemented.
* Static assets can be served.

### Out of Scope

* Note management functionality

---

## Milestone 3

List Notes.

### Acceptance Criteria

* Notes can be displayed from in-memory storage.
* Notes list page renders successfully.
* Empty state is handled appropriately.

### Out of Scope

* Creating notes
* Editing notes
* Deleting notes

---

## Milestone 4

Create Note.

### Acceptance Criteria

* User can create a note.
* New notes appear in the notes list.
* User is redirected appropriately after creation.

### Out of Scope

* Editing notes
* Deleting notes

---

## Milestone 5

Manage Note.

### Acceptance Criteria

* User can open an existing note.
* User can modify an existing note.
* User can save changes to a note.
* User can discard changes and return to the notes list.
* User can delete a note.
* Appropriate success and error flows are handled.

---

## Milestone 6

MySQL Integration.

### Acceptance Criteria

* MySQL repository implementation replaces in-memory storage.
* Existing functionality continues to work.
* No significant changes are required in handlers or services.
* Database schema is documented and reproducible.

---

# Architecture Decisions

This section records significant architectural decisions and the reasoning behind them.

Each entry should include:

* Date
* Decision
* Rationale
* Consequences

## Decision Log

*Use server-side rendered templates instead of a JavaScript frontend.
