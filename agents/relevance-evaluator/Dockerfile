FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY pkg/mas ./pkg/mas
COPY agents/relevance-evaluator ./agents/relevance-evaluator
WORKDIR /src/agents/relevance-evaluator
RUN go mod download && CGO_ENABLED=0 go build -o /agent .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /agent /agent
ENTRYPOINT ["/agent"]
