


# Hasin Ullah | DevOps Engineer Portfolio

A responsive personal portfolio for Hasin Ullah, a DevOps Engineer focused on CI/CD, Kubernetes, Docker, AWS, and DevSecOps. It is served by a small Go application that uses only the standard `net/http` package.

## Overview

- Pages: home, about, projects, and contact
- Dark navy design with cyan accents, responsive from mobile to desktop
- No frameworks and no third-party Go dependencies
- Static files are embedded in the binary with `go:embed`, so it runs from any directory

## Technologies

- Go (`net/http`, `embed`)
- HTML5, CSS3, and vanilla JavaScript
- Inline SVG icons (`static/images/icons.svg`)

## Project structure

## 2. GitHub Actions + Argo CD

![GitHub Actions and Argo CD Workflow](/static/images/github-actions-argocd-flow.png)

Create an end-to-end workflow using GitHub Actions for CI and Argo CD for GitOps-based Kubernetes delivery.

Learn workflow YAML, automated testing, image publishing and deployment.

**Estimated hands-on time:** 2 days

```
go-web-app/
├── main.go          # server, routing, static assets
├── main_test.go     # route, asset, link, and 404 tests
├── go.mod
├── README.md
├── LICENSE
└── static/
    ├── index.html
    ├── about.html
    ├── projects.html
    ├── contact.html
    ├── 404.html
    ├── css/style.css
    ├── js/script.js
    └── images/
        ├── favicon.svg
        ├── icons.svg
        └── projects/
```

## Run locally

```bash
go run .
```

Then visit <http://localhost:8080>.

To use another port, set `PORT`:

```bash
PORT=9090 go run .
```

## Routes

| Route | Purpose |
| --- | --- |
| `/` | Homepage |
| `/about` | About me |
| `/projects` | Projects |
| `/contact` | Contact |
| `/css/`, `/js/`, `/images/` | Static assets |
| `/home` | Redirects (301) to `/` |
| `/courses` | Redirects (301) to `/projects` |

Unknown paths return a 404 page. Methods other than `GET` and `HEAD` return 405.

## Run tests

```bash
gofmt -l .
go vet ./...
go test ./...
```
