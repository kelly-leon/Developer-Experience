# dx - Developer Experience CLI

The ultimate Swiss Army Knife for developers. Zero config, blazing fast, single binary.

## Quick Demo
Stop what you're doing and run this right now:
  ```sh 
go run github.com/kelly-leon/Developer-Experience@latest port --list
  ```

## Commands

- `dx env`: Catch missing environment variables before runtime.
- `dx port`: Find and kill processes hogging local development ports.
- `dx links`: Find dead links in your Markdown docs.
- `dx ignore`: Generate or update `.gitignore` files.
- `dx mig`: Catch dangerous SQL migrations before production.

```sh
dx mig --root ./migrations --ci
```

Run `dx --help` for usage and examples. Each command also accepts `--help` for its options.

## Install

```sh
go install github.com/kelly-leon/Developer-Experience@latest
```
