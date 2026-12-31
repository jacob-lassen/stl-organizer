# docker build --output . .       builds stl-organizer.exe into the current folder
# docker build --target test .    runs the Go tests

FROM node:26-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.26-alpine AS go
WORKDIR /src
COPY go.mod go.sum ./
COPY internal/ internal/

# The tests don't use the built page, so this target skips the Node image.
FROM go AS test
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go test ./internal/...

FROM go AS build
COPY cmd/ cmd/
COPY frontend/embed.go frontend/
COPY --from=frontend /src/frontend/dist/ frontend/dist/
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    GOOS=windows GOARCH=amd64 go build -o /stl-organizer.exe ./cmd/stl-organizer

FROM scratch
COPY --from=build /stl-organizer.exe /
