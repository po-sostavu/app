FROM golang:1.27.5-alpine3.24@sha256:73ccbb50bd7aee45389a12248d61e76f144a841429551fd6208201b535b09868 AS gosu-build

ENV CGO_ENABLED=0 GOTOOLCHAIN=local
ADD --checksum=sha256:207a2045e890d3ca3326027c5f585733085960b401a49dbc00e3bb628c054cf8 \
    https://codeload.github.com/tianon/gosu/tar.gz/refs/tags/1.20 /tmp/gosu.tar.gz
WORKDIR /src
RUN tar -xzf /tmp/gosu.tar.gz --strip-components=1
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod edit -require=golang.org/x/sys@v0.44.0 && \
    go mod tidy && \
    go build -mod=readonly -trimpath -ldflags="-s -w -X main.Version=1.20" -o /out/gosu .

FROM postgres:18.6-alpine3.24@sha256:123b17998ccaf47e53b502e8c6a1e79afd8f579c6f3eec83c563da026f957395 AS runtime

RUN apk add --no-cache 'zlib>=1.4-r0' \
        'busybox>=1.37.0-r35' 'busybox-binsh>=1.37.0-r35' 'ssl_client>=1.37.0-r35' \
        'libcrypto3>=3.5.10-r0' 'libssl3>=3.5.10-r0' \
        'krb5-libs>=1.22.5-r0' 'libxml2>=2.13.9-r5' 'libxslt>=1.1.43-r4'
COPY --from=gosu-build /out/gosu /usr/local/bin/gosu
RUN gosu nobody true
