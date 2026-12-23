# hello-world-go-vercel

Minimal Hello World Golang API example ready to deploy as a Vercel Serverless Function.

## Endpoints

| Method | Path | Description |
| :--- | :--- | :--- |
| `GET` | `/` | Returns `{ "message": "Hello, World!", "runtime": "go", "path": "/", "timestamp": "..." }` |
| `GET` | `/api` | Same as `/` |
| `GET` | `/api/hello?name=World` | Returns a personalized greeting (defaults to `World`) |
| `GET` | `/api/health` | Returns `{ "status": "ok" }` |

Any other path returns `404 Not Found` with JSON `{ "error": "not found", "path": "..." }`.

## Run Locally

```bash
go run ./cmd/server
```

Then open `http://localhost:8080/api/hello?name=Edwin`.

## Test

```bash
go test -v ./...
go vet ./...
```

## Deploy to Vercel

```bash
vercel --prod
```

`vercel.json` rewrites all incoming paths to `/api`, where `api/index.go` (`Handler`) handles routing.
