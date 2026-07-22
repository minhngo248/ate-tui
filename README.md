# ate-tui

Terminal UI for watching Agent Substrate actors and workers through the ate-api gRPC Gateway route.

## Configuration

Create `.env`:

```env
ATE_API_URL=172.18.0.6:80
TOKEN=<jwt-token>
REFRESH_INTERVAL=2s
```

`ATE_API_URL` is the plaintext Gateway listener address. `TOKEN` must be the raw JWT only, without the `Bearer ` prefix. The TUI sends `Authorization: Bearer <TOKEN>` metadata on every gRPC request.

## Run

```bash
go run .
```

Mouse is enabled. Click the `Resume` or `Suspend` cells in the Actors table to invoke the matching ate-api RPC. Press `q` or `Ctrl+C` to quit.
