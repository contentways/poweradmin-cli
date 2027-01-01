# Copyright (c) 2026 Contentways
# SPDX-License-Identifier: Apache-2.0

# The release build extracts each Linux binary into $TARGETPLATFORM/poweradmin
# within the build context. We only need to copy it into the final image.
FROM gcr.io/distroless/static:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

# OCI image annotations.
LABEL org.opencontainers.image.title="poweradmin-cli" \
      org.opencontainers.image.description="CLI for managing Poweradmin DNS" \
      org.opencontainers.image.source="https://github.com/contentways/poweradmin-cli" \
      org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.vendor="Contentways"

# BuildKit selects the binary for the target platform.
ARG TARGETPLATFORM
COPY ${TARGETPLATFORM}/poweradmin /usr/local/bin/poweradmin

# Run as nonroot user (uid 65532) provided by distroless.
USER nonroot:nonroot

ENTRYPOINT ["/usr/local/bin/poweradmin"]
