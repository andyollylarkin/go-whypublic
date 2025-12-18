# whypublic

`whypublic` is a go/analysis-based linter that ensures exported struct fields exist only when accompanied by a `// whypublic: ...` justification comment. It is designed to integrate with `golangci-lint` via the go/analysis plugin API.

## Running the analyzer directly

```bash
go run ./cmd/whypublic ./...
```

## Integrating with golangci-lint

1. Build the plugin binary:
   ```bash
   go build -buildmode=plugin -o whypublic.so ./plugin
   ```
2. Reference the plugin from `.golangci.yml`:
   ```yaml
   linters-settings:
     custom:
       whypublic:
         path: ./whypublic.so
         description: "Justifies exported struct fields"
         original-linter: goanalysis_metalinter
         settings:
           analyzers:
             - whypublic
   linters:
     enable:
       - whypublic
   ```
3. Run `golangci-lint run` as usual. Only struct fields containing `whypublic:` in their attached comments pass the check.

> **Note**
> The project depends on `golang.org/x/tools`. Run `go mod tidy` (or `go get golang.org/x/tools@latest`) in an environment with network access to populate `go.sum` before running tests.

## Testing

The analyzer is covered via `analysistest` cases:

```bash
go test ./...
```

## Directive format

Annotate an exported field with a justification comment to silence the warning, for example:

```go
type DTO struct {
    // whypublic: required for JSON serialization
    Name string
}
```
