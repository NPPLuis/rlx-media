FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/loyalty ./cmd/loyalty

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/loyalty /loyalty
EXPOSE 8088
ENTRYPOINT ["/loyalty"]
