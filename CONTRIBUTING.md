# Contribuir a linkwatch

Gracias por tu interés en mejorar el proyecto.

## Flujo local

1. Crea una rama descriptiva desde `main`.
2. Haz un cambio pequeño y enfocado.
3. Agrega o actualiza tests para el comportamiento modificado.
4. Ejecuta las verificaciones locales:

```powershell
gofmt -w cmd internal
go test ./...
go vet ./...
```

5. Abre un pull request explicando el problema, la solución y cómo validaste el cambio.

## Convenciones

- Usa nombres idiomáticos de Go.
- Prefiere la biblioteca estándar cuando sea suficiente.
- Mantén los errores explícitos y accionables.
- No agregues dependencias sin explicar su necesidad.
- Actualiza el README cuando cambie el uso de la CLI.
