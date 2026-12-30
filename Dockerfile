# The trial of the scale: made-up athletes, nothing saved. Build judoweight first: tools/go.sh build -trimpath -ldflags=-s -o judoweight .
FROM scratch
COPY judoweight /judoweight
USER 65534:65534
EXPOSE 4390
ENTRYPOINT ["/judoweight"]
