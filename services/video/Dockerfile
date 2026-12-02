FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/video ./cmd/video

# Alpine rather than distroless, because exports are rendered with FFmpeg.
FROM alpine:3.22
RUN apk add --no-cache ffmpeg \
    && adduser -D -H -u 65532 nonroot \
    # The export store. A named volume mounted here takes this directory's
    # owner, so the nonroot user can write to it.
    && mkdir -p /data && chown 65532:65532 /data
COPY fonts /fonts
COPY --from=build /out/video /video
USER 65532:65532
ENV FONT_DIR=/fonts
EXPOSE 8086
ENTRYPOINT ["/video"]
