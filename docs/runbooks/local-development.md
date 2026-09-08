# Local development

## Host requirements

The API race tests require a C compiler because Go's race detector uses cgo. On Ubuntu, install it with:

```bash
sudo apt-get update
sudo apt-get install -y build-essential
```

Verify the toolchain:

```bash
gcc --version
CGO_ENABLED=1 go test -race ./...
```

Run the command from `apps/api`, or use the Nx target from the repository root:

```bash
pnpm nx run api:test
```
