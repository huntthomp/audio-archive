FROM rabbitmq:4.2.3-management-alpine

COPY docker-entrypoint-override.sh /usr/local/bin/
RUN chmod +x /usr/local/bin/docker-entrypoint-override.sh

COPY healthcheck.sh /usr/local/bin/
RUN chmod +x /usr/local/bin/healthcheck.sh

COPY docker-entrypoint-init.d /docker-entrypoint-init.d
RUN chmod +x /docker-entrypoint-init.d/*.sh

ENTRYPOINT ["/usr/local/bin/docker-entrypoint-override.sh"]