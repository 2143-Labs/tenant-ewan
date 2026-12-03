# Build context is this directory (site/ in the repository). Both stages are
# pinned by digest; see README.md, "A small image".
FROM docker.io/library/golang:1.27-trixie@sha256:0265811751813d84b20ece57dc7af6c2f9832595c5e8dc3d138f05aca9f9bf28 AS build
WORKDIR /src
COPY server/ .
RUN CGO_ENABLED=0 go build -trimpath -ldflags=-s -o /server .

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /server /server
COPY public /site
ENTRYPOINT ["/server"]
