# Elastic Collision Simulation

This is a particle collision simulation using perfectly elastic physics, written in Go with Raylib bindings.

![demo](output.gif)

## Prerequisites

1.  **Go**: Ensure you have Go installed (version 1.18+ recommended).
2.  **C Compiler**: Because Raylib uses CGO, you need a C compiler.
    *   **Windows**: Install [MinGW-w64](https://www.mingw-w64.org/). Ensure `gcc` is in your system PATH.
    *   **Linux/macOS**: Ensure `gcc` or `clang` is available (usually installed by default or via `build-essential`).
3.  **Raylib Dependencies** (Linux only): You may need to install development headers (e.g., `libgl1-mesa-dev`, `libxi-dev`, `libxcursor-dev`, `libxrandr-dev`, `libxinerama-dev`).

## Setup

The dependencies are managed via `go.mod`. They should be downloaded automatically when you run the project, or you can manually download them:

```bash
go mod tidy
```

## Running the Simulation

Run the simulation directly using:

```bash
go run .
```

Or build and run:

```bash
go build -o collision.exe
./collision.exe
```
