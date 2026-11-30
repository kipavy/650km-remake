# Light image of the 650km remake (about 60 MB: static binary, assets/, data/). Built from the repository root after
# deploy/build.sh:   bash deploy/docker/build-image.sh
# The instance (config.yaml, 650km.db, backups/) lives in the /var/lib/650km volume, never in the image.
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /var/lib/650km
COPY bin/650km-linux-amd64 /app/650km
COPY assets /app/assets
COPY data /app/data
COPY config.example.yaml /app/config.example.yaml
EXPOSE 8650
VOLUME /var/lib/650km
ENTRYPOINT ["/app/650km", "-config", "/var/lib/650km/config.yaml"]
