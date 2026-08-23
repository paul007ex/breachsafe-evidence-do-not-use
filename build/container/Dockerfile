# SPDX-FileCopyrightText: BreachSAFE
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

ARG SOURCE_DATE_EPOCH

FROM scratch

ARG BUILD_COMMIT
ARG BUILD_VERSION
ARG EPACK_CORE_COMMIT
ARG EPACK_CORE_SHA256
ARG EPACK_CORE_VERSION
ARG EVIDENCE_PACK_SPEC_COMMIT

LABEL org.opencontainers.image.title="BreachSAFE Evidence" \
      org.opencontainers.image.description="Thin BreachSAFE Evidence coordinator with pinned official ePack core" \
      org.opencontainers.image.vendor="BreachSAFE" \
      org.opencontainers.image.source="https://github.com/paul007ex/breachsafe-evidence" \
      org.opencontainers.image.revision="${BUILD_COMMIT}" \
      org.opencontainers.image.version="${BUILD_VERSION}" \
      org.opencontainers.image.licenses="PolyForm-Noncommercial-1.0.0" \
      com.breachsafe.epack-core.version="${EPACK_CORE_VERSION}" \
      com.breachsafe.epack-core.commit="${EPACK_CORE_COMMIT}" \
      com.breachsafe.epack-core.sha256="${EPACK_CORE_SHA256}" \
      com.breachsafe.evidence-pack.spec-commit="${EVIDENCE_PACK_SPEC_COMMIT}"

COPY --chown=0:0 --chmod=0555 breachsafe-evidence /opt/breachsafe/bin/breachsafe-evidence
COPY --chown=0:0 --chmod=0555 epack-core /opt/breachsafe/bin/epack-core
COPY --chown=0:0 licenses/ /licenses/
COPY --chown=65532:65532 --chmod=0700 output/ /output/

USER 65532:65532
VOLUME ["/output"]
STOPSIGNAL SIGTERM
ENTRYPOINT ["/opt/breachsafe/bin/breachsafe-evidence"]
CMD ["seal"]
