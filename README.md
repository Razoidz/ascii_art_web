# ASCII Art Web

A small Go web application that converts text into ASCII art using selectable
banner styles.

## Requirements

- Go 1.16 or later

## Run

From the project directory, start the server:

```sh
go run server.go
```

Open [http://localhost:8080](http://localhost:8080) in your browser. Enter
printable ASCII text, choose a banner style, and select **Generate ASCII**.

## Banner styles

- Standard
- Shadow
- Thinkertoy

The application uses only the Go standard library.
