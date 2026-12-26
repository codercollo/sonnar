FROM golang:1.27.0-alpine AS build
ARG VERSION=dev
WORKDIR /src/backend
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags "-X main.version=${VERSION}" -o /out/sonnar ./cmd/sonnar

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=build /out/sonnar /usr/local/bin/sonnar
ENTRYPOINT ["/usr/local/bin/sonnar"]
CMD ["api"]