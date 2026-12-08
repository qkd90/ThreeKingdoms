FROM --platform=$BUILDPLATFORM golang:1.25-alpine AS build
ARG TARGETOS
ARG TARGETARCH
ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=$GOPROXY
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
RUN mkdir -p /out/data \
    && touch /out/data/.keep \
    && CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/jiangguan ./cmd/jiangguan

FROM scratch
COPY --from=build --chown=10001:10001 /out/ /
ENV LISTEN_ADDR=:28647 DATA_DIR=/data
EXPOSE 28647
VOLUME ["/data"]
USER 10001:10001
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 CMD ["/jiangguan", "healthcheck"]
ENTRYPOINT ["/jiangguan"]
