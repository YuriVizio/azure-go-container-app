
# --- Builder stage ---
FROM golang:1.22-alpine AS build
WORKDIR /src

COPY ./src/app ./
RUN apk add --no-cache ca-certificates &&     go mod download &&     CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/app ./cmd

# --- Runtime stage ---
FROM scratch
COPY --from=build /out/app /app
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

ENV APP_PORT=8444
EXPOSE 8444
ENTRYPOINT ["/app"]
