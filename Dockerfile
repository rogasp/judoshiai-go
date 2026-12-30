# The trial: made-up athletes and matches, nothing saved. Build judoshiai-go first: tools/go.sh build -trimpath -ldflags=-s -o judoshiai-go .
FROM scratch
COPY judoshiai-go /judoshiai-go
USER 65534:65534
EXPOSE 4390
ENTRYPOINT ["/judoshiai-go"]
