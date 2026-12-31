# The trial: made-up athletes and matches, nothing saved. Build judoshiai-go first: tools/go.sh build -trimpath -ldflags=-s -o judoshiai-go .
# The main program needs somewhere for its file: run with --tmpfs /tmp, or it is left out.
FROM scratch
COPY judoshiai-go /judoshiai-go
USER 65534:65534
EXPOSE 4390
ENTRYPOINT ["/judoshiai-go"]
