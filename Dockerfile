FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e AS certs
RUN apk add --no-cache ca-certificates

FROM scratch
ARG TARGETPLATFORM

COPY --from=certs /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

COPY $TARGETPLATFORM/meinberg_ltos_exporter /bin/meinberg_ltos_exporter

USER 65534:65534

EXPOSE 10123
ENTRYPOINT ["/bin/meinberg_ltos_exporter"]
