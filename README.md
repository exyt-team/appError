> [Leer en español](README.es.md)

# appError

A Go library for standardized error handling in backend services. It provides typed errors, automatic HTTP status code resolution, caller location capture, trace ID propagation through `context.Context`, and full compatibility with the standard `errors` package.

---

## How It Works

Every error in the library is an `*AppError` — a struct that carries:

| Field | Description |
|---|---|
| `Type` | Semantic error type (e.g. `NOT_FOUND`, `VALIDATION`) |
| `Code` | Machine-readable code, defaults to the type string, overridable |
| `Message` | Internal developer message |
| `UserMessage` | Optional human-facing message safe to expose to end users |
| `Details` | Optional list of detail strings (e.g. field-level validation errors) |
| `TraceID` | Request trace ID, injected automatically from `context.Context` |
| `Location` | File and line where the error was created, hidden from JSON output |
| `Err` | The underlying wrapped error, supports `errors.Is` / `errors.As` |

**Error type → HTTP status mapping** is resolved by `HTTPStatus(e)`, keeping HTTP concerns out of the domain layer. All 21 error types map to a specific HTTP status code.

**Caller location** is captured automatically via `runtime.Caller` at the moment of construction — no manual stack annotation needed.

**Trace ID propagation** works through standard `context.Context`: store the ID once at the request boundary, retrieve it in any error constructor via `FromContext`.

---

## Error Types

### 4xx — Client errors

| Constructor | Type constant | HTTP |
|---|---|---|
| `NewBadRequest` | `TypeBadRequest` | 400 |
| `NewValidation` | `TypeValidation` | 400 |
| `NewUnauthenticated` | `TypeUnauthenticated` | 401 |
| `NewForbidden` | `TypeForbidden` | 403 |
| `NewNotFound` | `TypeNotFound` | 404 |
| `NewMethodNotAllowed` | `TypeMethodNotAllowed` | 405 |
| `NewRequestTimeout` | `TypeRequestTimeout` | 408 |
| `NewConflict` | `TypeConflict` | 409 |
| `NewAlreadyExists` | `TypeAlreadyExists` | 409 |
| `NewGone` | `TypeGone` | 410 |
| `NewPreconditionFailed` | `TypePreconditionFailed` | 412 |
| `NewPayloadTooLarge` | `TypePayloadTooLarge` | 413 |
| `NewUnsupportedMedia` | `TypeUnsupportedMedia` | 415 |
| `NewUnprocessable` | `TypeUnprocessable` | 422 |
| `NewRateLimited` | `TypeRateLimited` | 429 |

### 5xx — Server errors

| Constructor | Type constant | HTTP |
|---|---|---|
| `NewInternal` | `TypeInternal` | 500 |
| `NewNotImplemented` | `TypeNotImplemented` | 501 |
| `NewBadGateway` | `TypeBadGateway` | 502 |
| `NewUnavailable` | `TypeUnavailable` | 503 |
| `NewTimeout` | `TypeTimeout` | 504 |
| `NewInsufficientStorage` | `TypeInsufficientStorage` | 507 |

---

## Project Structure

```
appError/
├── go.mod              # module github.com/exyt-team/appError, go 1.22
├── app_error.go        # AppError struct, NewAppError, options, Unwrap, Error()
├── types.go            # All ErrorType constants and named constructors
├── http.go             # HTTPStatus() — maps ErrorType to HTTP status code
├── errors.go           # Wrap(), Is(), As() — stdlib errors compatibility
├── trace.go            # ContextWithTraceID(), TraceIDFromContext(), FromContext()
└── appError_test.go    # Full unit test suite
```

---

## Getting Started

### 1. Add the dependency

```bash
go get github.com/exyt-team/appError@v1.0.0
```

### 2. Use named constructors

```go
import appError "github.com/exyt-team/appError"

func GetUser(id string) (*User, error) {
    user, err := db.Find(id)
    if err != nil {
        return nil, appError.NewNotFound("user not found", err)
    }
    return user, nil
}
```

### 3. Respond in HTTP handlers

The library is framework-agnostic. Only the response line changes depending on which framework you use.

**net/http (stdlib)**
```go
func handler(w http.ResponseWriter, r *http.Request) {
    user, err := GetUser(r.PathValue("id"))
    if err != nil {
        e, _ := appError.As(err)
        w.WriteHeader(appError.HTTPStatus(e))
        json.NewEncoder(w).Encode(e)
        return
    }
    json.NewEncoder(w).Encode(user)
}
```

**Gin**
```go
func GetUser(c *gin.Context) {
    user, err := service.GetUser(c.Param("id"))
    if err != nil {
        e, _ := appError.As(err)
        c.JSON(appError.HTTPStatus(e), e)
        return
    }
    c.JSON(http.StatusOK, user)
}
```

**Echo**
```go
func GetUser(c echo.Context) error {
    user, err := service.GetUser(c.Param("id"))
    if err != nil {
        e, _ := appError.As(err)
        return c.JSON(appError.HTTPStatus(e), e)
    }
    return c.JSON(http.StatusOK, user)
}
```

**JSON response example:**
```json
{
  "type": "NOT_FOUND",
  "message": "user not found",
  "code": "NOT_FOUND",
  "user_message": "",
  "trace_id": "req-abc-123"
}
```

### 4. Propagate trace IDs through context

```go
// At the request boundary (middleware):
ctx := appError.ContextWithTraceID(r.Context(), requestID)

// Deep in the service layer — trace ID is injected automatically:
return appError.FromContext(ctx, appError.TypeInternal, "db failure", err)
```

### 5. Use options for richer errors

```go
appError.NewValidation("invalid input", nil,
    appError.WithCode("USER_EMAIL_INVALID"),
    appError.WithUserMessage("The email address is not valid."),
    appError.WithDetails([]string{"field: email", "reason: missing @"}),
)
```

### 6. Check error types

```go
// Check the type of any error in the chain:
if appError.Is(err, appError.TypeNotFound) {
    // handle not found
}

// Extract the full AppError:
if e, ok := appError.As(err); ok {
    log.Printf("location: %s", e.Location)
}

// Wrap an existing error with a new type:
return appError.Wrap(appError.TypeBadGateway, "payment service failed", err)
```

### Available options

| Option | Description |
|---|---|
| `WithCode(code string)` | Override the default code (defaults to the type string) |
| `WithUserMessage(msg string)` | Set a safe, human-facing message |
| `WithDetails(details []string)` | Add a list of detail strings |
| `WithTraceID(id string)` | Manually attach a trace ID |

### Run tests

```bash
go test ./...
```

---

## Creator

Developed by **Exyt** as an internal library for standardized error handling across Go backend services.
