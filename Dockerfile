# Tests and builds the plugin. `./build.sh` runs it and leaves dist/fablarr-for-silo.
FROM golang:1.26.12 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go vet ./... && go test ./...
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/fablarr-for-silo .
RUN CGO_ENABLED=0 go build -trimpath -o /pretend-fablarr ./cmd/pretend-fablarr

FROM scratch AS pretend
COPY --from=build /pretend-fablarr /pretend-fablarr
CMD ["/pretend-fablarr"]

FROM scratch AS plugin
COPY --from=build /out /
