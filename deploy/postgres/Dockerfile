FROM postgres:16.16-alpine3.24@sha256:f2f98726820d0342055351c6e9d36e705f5bfffb3dd53ff556325114b08afb6d

# Require the Alpine OpenSSL fix for CVE-2026-124709.
# The entrypoint uses gosu only when started as root.
RUN apk add --no-cache 'libxml2>=2.13.9-r5' 'libcrypto3>=3.5.9-r2' 'libssl3>=3.5.9-r2' \
    && rm /usr/local/bin/gosu /usr/local/bin/su-exec
USER 70:70
