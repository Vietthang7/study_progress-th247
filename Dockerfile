FROM --platform=linux/amd64 golang:1.22rc1-alpine AS gobuilder
WORKDIR /backend
ENV CGO_ENABLED=0

#ENV GOPROXY=https://goproxy.cn
ENV GOPROXY=https://proxy.golang.org,direct
RUN go clean -modcache

COPY . .
RUN go mod tidy
RUN mkdir -p /out/

ARG TARGETOS
ARG TARGETARCH
RUN GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -buildvcs=false -o /out/server ./cmd/server

# FROM scratch AS bin
FROM alpine:3.15 AS bin
WORKDIR /app

# Install deps
RUN apk add --no-cache curl tar gzip graphicsmagick

# Install Pandoc manually
RUN curl -L https://github.com/jgm/pandoc/releases/download/3.6.4/pandoc-3.6.4-linux-amd64.tar.gz \
  | tar xz && \
  cp -r pandoc-3.6.4/bin/* /usr/local/bin/ && \
  rm -rf pandoc-3.6.4

#COPY --from=gobuilder ./backend/config.yaml .
COPY --from=gobuilder /out/server server

CMD ["./server"]
