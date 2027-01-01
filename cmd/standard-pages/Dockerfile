# The standard pages. Build from the root of the repository:
#   docker build -f cmd/standard-pages/Dockerfile -t standard-pages .
# It needs no files of its own: run it with --read-only --cap-drop ALL --security-opt no-new-privileges, on a network where it
# reaches CompDesk and nothing else. STANDARD_PAGES_CLOUD and STANDARD_PAGES_SECRET have to be set.
FROM golang:1.26 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags=-s -o /standard-pages ./cmd/standard-pages

FROM scratch
COPY --from=build /standard-pages /standard-pages
COPY COPYING NOTICE /
USER 65534:65534
EXPOSE 4395
HEALTHCHECK --interval=30s --timeout=5s --retries=3 CMD ["/standard-pages", "-check", "http://127.0.0.1:4395/healthz"]
ENTRYPOINT ["/standard-pages"]
