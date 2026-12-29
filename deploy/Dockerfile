FROM scratch
ENV GOMEMLIMIT=180MiB
COPY --chmod=0555 matilda-geo /matilda-geo
USER 65532:65532
ENTRYPOINT ["/matilda-geo"]
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 CMD ["/matilda-geo", "-check"]
