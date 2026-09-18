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

## Local object storage

`pnpm nx serve api` starts MinIO and creates the private
`comledge-local-files` bucket. The API signs browser uploads against
`http://localhost:9000` while it accesses MinIO internally through the Docker
network. The default console is available at `http://localhost:9001` with the
development credentials from `apps/api/.env.example`.

Production uses the same S3-compatible adapter. Leave `STORAGE_ENDPOINT` and
`STORAGE_PUBLIC_ENDPOINT` empty, set the AWS region and bucket, disable path
style, and provide credentials through the AWS default credential chain.
