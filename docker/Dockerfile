FROM golang:1.25-alpine AS builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /cine-server ./cmd/cine-server

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /cine-server /cine-server

EXPOSE 8080

ENTRYPOINT ["/cine-server"]
