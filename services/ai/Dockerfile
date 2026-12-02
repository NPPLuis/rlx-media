FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ai ./cmd/ai \
    # The result store. A named volume mounted here takes this directory's
    # owner, so the nonroot user can write to it.
    && mkdir -p /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build --chown=65532:65532 /out/data /data
COPY --from=build /out/ai /ai
EXPOSE 8087
ENTRYPOINT ["/ai"]
