FROM golang@sha256:1ae0735f00daffa3aaf1363a5184c0d2dc55c78e3db4ec70241cdac97bf84b59 AS build
WORKDIR /src
COPY go.mod main.go main_test.go cases.json ./
ENV CGO_ENABLED=0 GOPROXY=off GOTOOLCHAIN=local
RUN go test ./... && go build -trimpath -buildvcs=false -o /agent .
FROM scratch
LABEL org.opencontainers.image.source="https://github.com/ieuD/my-agent"
COPY --from=build /agent /agent
USER 65534:65534
ENTRYPOINT ["/agent"]
