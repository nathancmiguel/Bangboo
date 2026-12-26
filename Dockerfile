FROM golang:alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ cmd/
COPY internal/ internal/

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/bangboo ./cmd/bot

FROM alpine:latest

RUN apk add --no-cache ca-certificates

ENV GOMEMLIMIT=100MiB

WORKDIR /app

COPY --from=builder /out/bangboo ./bangboo
COPY .env ./.env
COPY data/ ./data/
COPY assets/cards/ ./assets/cards/
COPY assets/fonts/ ./assets/fonts/
COPY assets/member/ ./assets/member/

CMD ["./bangboo"]
