> [Read in English](README.md)

# appError

Librería de Go para el manejo estandarizado de errores en servicios backend. Provee errores tipados, resolución automática de códigos HTTP, captura de la ubicación del llamador, propagación de trace IDs a través de `context.Context`, y compatibilidad total con el paquete estándar `errors`.

---

## Cómo funciona

Cada error de la librería es un `*AppError` — una struct que contiene:

| Campo | Descripción |
|---|---|
| `Type` | Tipo semántico del error (ej. `NOT_FOUND`, `VALIDATION`) |
| `Code` | Código legible por máquina, por defecto igual al tipo, sobrescribible |
| `Message` | Mensaje interno para el desarrollador |
| `UserMessage` | Mensaje opcional para mostrar al usuario final |
| `Details` | Lista opcional de detalles (ej. errores por campo en validaciones) |
| `TraceID` | ID de trazabilidad, inyectado automáticamente desde `context.Context` |
| `Location` | Archivo y línea donde se creó el error, oculto en el JSON |
| `Err` | Error subyacente envuelto, compatible con `errors.Is` / `errors.As` |

**El mapeo tipo de error → código HTTP** se resuelve con `HTTPStatus(e)`, manteniendo las responsabilidades HTTP fuera de la capa de dominio. Los 21 tipos de error tienen su código HTTP correspondiente.

**La ubicación del llamador** se captura automáticamente via `runtime.Caller` en el momento de la construcción — sin anotaciones manuales de pila.

**La propagación del Trace ID** funciona a través del `context.Context` estándar: se almacena el ID una vez en el límite del request y se recupera automáticamente en cualquier constructor de error mediante `FromContext`.

---

## Tipos de error

### 4xx — Errores del cliente

| Constructor | Constante de tipo | HTTP |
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

### 5xx — Errores del servidor

| Constructor | Constante de tipo | HTTP |
|---|---|---|
| `NewInternal` | `TypeInternal` | 500 |
| `NewNotImplemented` | `TypeNotImplemented` | 501 |
| `NewBadGateway` | `TypeBadGateway` | 502 |
| `NewUnavailable` | `TypeUnavailable` | 503 |
| `NewTimeout` | `TypeTimeout` | 504 |
| `NewInsufficientStorage` | `TypeInsufficientStorage` | 507 |

---

## Estructura del proyecto

```
appError/
├── go.mod              # módulo github.com/exyt-team/appError, go 1.22
├── app_error.go        # struct AppError, NewAppError, opciones, Unwrap, Error()
├── types.go            # Todas las constantes ErrorType y constructores nombrados
├── http.go             # HTTPStatus() — mapea ErrorType a código HTTP
├── errors.go           # Wrap(), Is(), As() — compatibilidad con errors de stdlib
├── trace.go            # ContextWithTraceID(), TraceIDFromContext(), FromContext()
└── appError_test.go    # Suite completa de tests unitarios
```

---

## Cómo implementarlo en un proyecto

### 1. Agregar la dependencia

```bash
go get github.com/exyt-team/appError@v1.0.0
```

### 2. Usar los constructores nombrados

```go
import appError "github.com/exyt-team/appError"

func ObtenerUsuario(id string) (*Usuario, error) {
    usuario, err := db.Find(id)
    if err != nil {
        return nil, appError.NewNotFound("usuario no encontrado", err)
    }
    return usuario, nil
}
```

### 3. Responder en los handlers HTTP

La librería es agnóstica al framework. Solo cambia la línea de respuesta según el framework que uses.

**net/http (stdlib)**
```go
func handler(w http.ResponseWriter, r *http.Request) {
    usuario, err := ObtenerUsuario(r.PathValue("id"))
    if err != nil {
        e, _ := appError.As(err)
        w.WriteHeader(appError.HTTPStatus(e))
        json.NewEncoder(w).Encode(e)
        return
    }
    json.NewEncoder(w).Encode(usuario)
}
```

**Gin**
```go
func ObtenerUsuario(c *gin.Context) {
    usuario, err := service.ObtenerUsuario(c.Param("id"))
    if err != nil {
        e, _ := appError.As(err)
        c.JSON(appError.HTTPStatus(e), e)
        return
    }
    c.JSON(http.StatusOK, usuario)
}
```

**Echo**
```go
func ObtenerUsuario(c echo.Context) error {
    usuario, err := service.ObtenerUsuario(c.Param("id"))
    if err != nil {
        e, _ := appError.As(err)
        return c.JSON(appError.HTTPStatus(e), e)
    }
    return c.JSON(http.StatusOK, usuario)
}
```

**Ejemplo de respuesta JSON:**
```json
{
  "type": "NOT_FOUND",
  "message": "usuario no encontrado",
  "code": "NOT_FOUND",
  "user_message": "",
  "trace_id": "req-abc-123"
}
```

### 4. Propagar el trace ID a través del contexto

```go
// En el middleware, al inicio del request:
ctx := appError.ContextWithTraceID(r.Context(), requestID)

// En la capa de servicio — el trace ID se inyecta automáticamente:
return appError.FromContext(ctx, appError.TypeInternal, "fallo en la base de datos", err)
```

### 5. Usar opciones para errores más ricos

```go
appError.NewValidation("datos inválidos", nil,
    appError.WithCode("USER_EMAIL_INVALIDO"),
    appError.WithUserMessage("La dirección de correo no es válida."),
    appError.WithDetails([]string{"campo: email", "razón: falta el @"}),
)
```

### 6. Verificar tipos de error

```go
// Verificar el tipo de cualquier error en la cadena:
if appError.Is(err, appError.TypeNotFound) {
    // manejar not found
}

// Extraer el AppError completo:
if e, ok := appError.As(err); ok {
    log.Printf("ubicación: %s", e.Location)
}

// Envolver un error existente con un nuevo tipo:
return appError.Wrap(appError.TypeBadGateway, "falló el servicio de pagos", err)
```

### Opciones disponibles

| Opción | Descripción |
|---|---|
| `WithCode(code string)` | Sobreescribe el código por defecto (que es igual al tipo) |
| `WithUserMessage(msg string)` | Define un mensaje seguro para mostrar al usuario |
| `WithDetails(details []string)` | Agrega una lista de detalles del error |
| `WithTraceID(id string)` | Adjunta manualmente un trace ID |

### Ejecutar los tests

```bash
go test ./...
```

---

## Creador

Desarrollado por **Exyt** como librería interna para el manejo estandarizado de errores en servicios backend escritos en Go.
