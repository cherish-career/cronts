FROM golang:1.25-alpine AS deps
WORKDIR /src
ARG GOPROXY=https://proxy.golang.org|https://goproxy.cn|direct
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download

FROM deps AS build
COPY gateway ./gateway
COPY user ./user
COPY cronts ./cronts
ARG SERVICE
RUN --mount=type=cache,target=/root/.cache/go-build \
    go build -mod=readonly -trimpath -tags timetzdata -ldflags="-s -w" \
    -o /out/server ./${SERVICE}/cmd/${SERVICE}

FROM alpine:3.22
WORKDIR /app
RUN mkdir log && chown nobody:nobody log
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/server /app/server
ENV TZ=Asia/Shanghai GIN_MODE=release
USER nobody
ENTRYPOINT ["/app/server", "-conf", "/app/configs"]
