FROM node:24-bookworm-slim AS ui
WORKDIR /web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.27-bookworm AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY game ./game
COPY main.go .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /tilewars .

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=server /tilewars .
COPY --from=ui /web/dist ./web/dist
COPY docs/demo-100.mp4 ./web/dist/demo-100.mp4
EXPOSE 8080
ENTRYPOINT ["/app/tilewars"]
