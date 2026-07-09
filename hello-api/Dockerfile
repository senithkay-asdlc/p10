FROM golang:1.25-alpine AS builder
WORKDIR /src
# Copy only go.mod here — it is ALWAYS present. Do NOT name go.sum as a
# COPY source: a stdlib-only service has no external deps and therefore
# no go.sum, and `COPY go.mod go.sum ./` HARD-FAILS the build when it is
# absent. When a go.sum does exist it is brought in by the `COPY . .` below.
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags='-s -w' -o /out/app ./

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /out/app /app
EXPOSE 9090
ENTRYPOINT ["/app"]
