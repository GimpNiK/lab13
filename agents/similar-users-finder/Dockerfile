FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY pkg/mas ./pkg/mas
COPY agents/similar-users-finder ./agents/similar-users-finder
WORKDIR /src/agents/similar-users-finder
RUN go mod download && CGO_ENABLED=0 go build -o /agent .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /agent /agent
ENTRYPOINT ["/agent"]
