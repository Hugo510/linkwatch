# linkwatch

CLI para comprobar URLs y detectar respuestas HTTP fallidas.

## Estado

Segunda iteración: comprobación concurrente con un worker pool configurable.

## Requisitos

- Go 1.24.1 o posterior

## Uso

```powershell
go run ./cmd/linkwatch https://go.dev https://example.com/not-found
go run ./cmd/linkwatch --timeout=2s https://go.dev
go run ./cmd/linkwatch --workers=8 https://go.dev https://example.com
```

El proceso termina con código `1` si alguna URL no puede consultarse o devuelve `4xx/5xx`.

## Desarrollo

```powershell
go test ./...
go vet ./...
gofmt -w .
```

## Próximas iteraciones

- [ ] aceptar URLs desde un archivo
- [x] añadir concurrencia limitada con worker pool
- [x] cancelar el rastreo con `context.Context` al pulsar `Ctrl+C`
- [ ] exportar resultados a JSON y CSV
- [ ] rastrear enlaces internos de una página HTML
- [ ] agregar GitHub Actions y releases multiplataforma
