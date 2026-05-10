# Go Programming Practice

This repository is dedicated to learning and practicing the **Go (Golang)** programming language. It covers fundamental concepts, project structure, and Go's unique way of handling packages and modules.

## 🚀 Learning Objectives

- Understanding the `package main` and `func main()` entry points.
- Organizing code using the **"One Folder = One Package"** rule.
- Mastering **Exported (Public)** vs. **Unexported (Private)** functions.
- Managing dependencies with `go mod`.

## 📂 Project Structure

```text
.
├── go.mod                # Module definition
├── main.go               # Main entry point
└── calculator/           # Practice package for exports
      └── math.go         # Logic with Exported/Private functions