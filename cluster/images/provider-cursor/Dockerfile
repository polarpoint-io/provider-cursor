# Has CA certificates and a non-root user, and no shell or package manager.
FROM gcr.io/distroless/static-debian12:nonroot

ARG TARGETOS
ARG TARGETARCH

# The Cursor Terraform provider is compiled into this binary, so the image has
# no Terraform CLI and no provider plugin.
ADD "bin/${TARGETOS}_${TARGETARCH}/provider" /usr/local/bin/provider

USER 65532:65532
EXPOSE 8080

ENTRYPOINT ["provider"]
