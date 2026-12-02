FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/brands ./cmd/brands
# The file store. A named volume mounted here takes this directory's owner,
# so the nonroot user (65532) can write to it.
RUN mkdir -p /out/data && chown 65532:65532 /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/brands /brands
COPY --from=build --chown=65532:65532 /out/data /data
EXPOSE 8082
ENTRYPOINT ["/brands"]
