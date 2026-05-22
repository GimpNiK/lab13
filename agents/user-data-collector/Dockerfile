FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY pkg/mas ./pkg/mas
COPY agents/user-data-collector ./agents/user-data-collector
WORKDIR /src/agents/user-data-collector
RUN go mod download && CGO_ENABLED=0 go build -o /agent .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /agent /agent
ENTRYPOINT ["/agent"]
