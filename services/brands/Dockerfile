FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/brands ./cmd/brands

# Alpine rather than distroless, because uploads are probed with FFprobe and
# video thumbnails are drawn with FFmpeg.
FROM alpine:3.22
RUN apk add --no-cache ffmpeg \
    && adduser -D -H -u 65532 nonroot \
    # The file store. A named volume mounted here takes this directory's
    # owner, so the nonroot user can write to it.
    && mkdir -p /data && chown 65532:65532 /data
COPY --from=build /out/brands /brands
USER 65532:65532
EXPOSE 8082
ENTRYPOINT ["/brands"]
