FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ai ./cmd/ai

# Alpine rather than distroless, because subtitle jobs take the sound out of
# a file with FFmpeg.
FROM alpine:3.22
RUN apk add --no-cache ffmpeg \
    && adduser -D -H -u 65532 nonroot \
    # The result store. A named volume mounted here takes this directory's
    # owner, so the nonroot user can write to it.
    && mkdir -p /data && chown 65532:65532 /data
COPY --from=build /out/ai /ai
USER 65532:65532
EXPOSE 8087
ENTRYPOINT ["/ai"]
