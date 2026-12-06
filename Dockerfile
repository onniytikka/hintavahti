# Stage 1: build the React page.
FROM node:22-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Stage 2: build a static Go binary (CGO off = no C libraries needed at runtime).
FROM golang:1.24-alpine AS api
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /hintavahti ./cmd/hintavahti

# Stage 3: a tiny image with only the binary and the page. distroless has no shell and
# runs as a non-root user; the time zone data is embedded in the binary (time/tzdata).
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=api /hintavahti /hintavahti
COPY --from=web /web/dist /web
ENV WEB_DIR=/web PORT=8080
EXPOSE 8080
ENTRYPOINT ["/hintavahti"]
