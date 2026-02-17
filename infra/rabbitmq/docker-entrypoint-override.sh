#!/bin/bash
set -e

docker_process_init_files() {
	local f
	for f; do
        printf '%s: running %s\n' "$0" "$f"
        "$f"
    done

    touch /tmp/init_process_complete
}

_main() {
    echo "Running main init"

    # Run native initialization script 
    /usr/local/bin/docker-entrypoint.sh rabbitmq-server &
    rabbitmq_pid=$!

    # Add a short sleep to mitigate RabbitMQ startup errors
    # References:
    # - Custom Docker entrypoint approach: https://github.com/lukebakken/stackoverflow-72318314-1466825/blob/main/custom-docker-entrypoint.sh
    # - Related RabbitMQ startup issues:
    #     https://github.com/docker-library/rabbitmq/issues/114
    #     https://github.com/docker-library/rabbitmq/issues/318
    sleep 1

    echo "Waiting for RabbitMQ to be ready..."
    until rabbitmqctl status >/dev/null 2>&1; do
        sleep 1
    done

    printf "\n\nRabbitMQ is ready, running init scripts...\n\n"
    docker_process_init_files /docker-entrypoint-init.d/*

    wait $rabbitmq_pid
}


_main