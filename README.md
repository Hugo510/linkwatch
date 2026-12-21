# linkwatch

[![CI](https://github.com/Hugo510/linkwatch/actions/workflows/ci.yml/badge.svg)](https://github.com/Hugo510/linkwatch/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/Hugo510/linkwatch.svg)](https://pkg.go.dev/github.com/Hugo510/linkwatch)

Una CLI pequeña para comprobar URLs en paralelo y detectar enlaces que fallan.

## Por qué existe

`linkwatch` es un proyecto de aprendizaje para practicar Go con un caso de uso realista: networking HTTP, concurrencia limitada, cancelación, tests y automatización en GitHub Actions.

## Estado

Versión inicial funcional. Actualmente comprueba URLs HTTP/HTTPS de forma concurrente y devuelve un código de salida distinto de cero si encuentra un error.

## Características

- Worker pool configurable mediante `--workers`.
- Timeout independiente por solicitud mediante `--timeout`.
- Cancelación limpia con `Ctrl+C`.
- Resultados impresos en el mismo orden de entrada.
- URLs cargadas desde archivo, ignorando líneas vacías y comentarios `#`.
- Salida en formatos `text`, `json` y `csv`.
- Descubrimiento de enlaces HTML del mismo host con `--crawl`.
- Tests con servidores HTTP locales, sin depender de Internet.
- Código organizado en una CLI y un paquete reutilizable.

## Requisitos

- Go 1.24.1 o posterior

## Uso

```powershell
go run ./cmd/linkwatch https://go.dev https://example.com/not-found
go run ./cmd/linkwatch --timeout=2s https://go.dev
go run ./cmd/linkwatch --workers=8 https://go.dev https://example.com
go run ./cmd/linkwatch --input=urls.txt --format=json > results.json
go run ./cmd/linkwatch --input=urls.txt --format=csv > results.csv
go run ./cmd/linkwatch --crawl=https://example.com --workers=8
```

El archivo de entrada contiene una URL por línea. Las líneas vacías y las que empiezan con `#` se ignoran. Puedes combinar URLs posicionales con `--input`.

Ejemplo de salida:

```text
OK    200 https://example.com (142ms)
FAIL  404 https://example.com/missing (89ms)
```

## Limitaciones conocidas

`--crawl` descarga una sola página HTML y comprueba los enlaces del mismo host que encuentra en ella. No hace crawling recursivo, no ejecuta JavaScript y no descubre enlaces generados dinámicamente por el navegador.

## Releases

Las releases se publican automáticamente cuando se sube un tag con formato `v*`:

```powershell
git tag v0.1.0
git push origin v0.1.0
```

Cada release incluye binarios para Linux amd64, Windows amd64, macOS amd64 y macOS arm64, además de `SHA256SUMS`.

También puedes compilar un binario:

```powershell
go build -o bin/linkwatch.exe ./cmd/linkwatch
./bin/linkwatch.exe --workers=4 https://go.dev
```

El proceso termina con:

- `0` si todas las URLs responden correctamente.
- `1` si alguna URL no puede consultarse o devuelve `4xx/5xx`.
- `2` si la configuración de la CLI es inválida.
- `130` si la ejecución se cancela con `Ctrl+C`.

## Desarrollo

```powershell
go test ./...
go test -race ./...
go vet ./...
gofmt -d .
```

## Arquitectura

```text
cmd/linkwatch/          Entrada CLI, flags y código de salida
internal/checker/       Cliente HTTP, worker pool y resultados
internal/crawler/       Descubrimiento de enlaces HTML del mismo host
.github/workflows/      Verificaciones automáticas en cada push/PR
```

## Roadmap

- [x] comprobar URLs individuales
- [x] añadir concurrencia limitada con worker pool
- [x] cancelar el rastreo con `context.Context`
- [x] aceptar URLs desde un archivo
- [x] exportar resultados a JSON y CSV
- [x] rastrear enlaces internos de una página HTML
- [x] agregar releases multiplataforma

## Contribuir

Consulta [CONTRIBUTING.md](CONTRIBUTING.md) para conocer el flujo de desarrollo.

## Licencia

Este proyecto está disponible bajo la [licencia MIT](LICENSE).
