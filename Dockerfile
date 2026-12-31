# Tests and builds the plugin. `./build.sh` runs it and leaves one file for each kind of processor in dist/.
FROM --platform=$BUILDPLATFORM golang:1.26.12 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go vet ./... && go test ./...
RUN for arch in amd64 arm64; do \
    CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -ldflags="-s -w" -o /out/fablarr-for-silo-$arch . || exit 1; \
  done

FROM scratch
COPY --from=build /out /
