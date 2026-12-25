FROM golang:alpine AS builder

WORKDIR /app

ENV GOPROXY=https://goproxy.cn,direct
ENV GO111MODULE=on
ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOARCH=amd64

COPY go.mod go.sum ./
RUN go mod download
COPY . .

RUN go build -trimpath -o main ./cmd/{{.Module}}

FROM alpine:latest AS prod

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

ENV TZ=Asia/Shanghai

COPY --from=builder /app/main .
COPY --from=builder /app/config/{{.Project}}.yaml ./config/{{.Project}}.yaml

CMD ["./main"]
