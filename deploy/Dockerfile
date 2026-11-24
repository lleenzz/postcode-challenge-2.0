FROM caddy:2.11.3-alpine
RUN cp /usr/bin/caddy /usr/local/bin/caddy
ENTRYPOINT ["/usr/local/bin/caddy"]
CMD ["run", "--config", "/etc/caddy/Caddyfile", "--adapter", "caddyfile"]
