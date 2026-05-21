# golive

A small Go static-file development server with browser live reload via Server-Sent Events.

## Features

- Serves static files from the current directory.
- Maps `/` to `index.html`.
- Injects a small live-reload script into served HTML files.
- Watches the current directory for file changes.
- Notifies connected browsers through Server-Sent Events.
- Shows a custom live-reloading 404 page for missing files.

## Build

Run the checks first:

```sh
go test ./...
go vet ./...
```

Build the binary:

```sh
go build -o bin/golive .
```

On Windows, you may prefer:

```sh
go build -o bin/golive.exe .
```

## Run from source

```sh
go run .
```

Then open:

```txt
http://localhost:8080
```

## Run the built binary

From the directory you want to serve:

```sh
/path/to/golive
```

On Windows:

```sh
C:\path\to\golive.exe
```

Then open:

```txt
http://localhost:8080
```

## Development

The browser-side live-reload client is written in TypeScript:

```txt
sse.ts
```

and compiled to:

```txt
sse.js
```

The Go server injects `sse.js` into HTML pages before serving them.
