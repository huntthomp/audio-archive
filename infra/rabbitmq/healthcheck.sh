#!/bin/sh
set -e

if ! rabbitmq-diagnostics -q ping; then
    exit 1
fi

if [ ! -f /tmp/init_process_complete ]; then
    echo "RabbitMQ setup completed"
    exit 1
fi

exit 0