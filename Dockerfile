FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG RELEASE=develop
ARG GIT_HASH=unknown

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags "-X main.appVersion=${RELEASE} -X main.gitHash=${GIT_HASH}" \
    -o /bot ./cmd/bot

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /bot /bot

RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser

EXPOSE 8443

ENTRYPOINT ["/bot"]
