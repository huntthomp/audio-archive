#!/bin/bash
set -e

echo "Creating queues..."

rabbitmqadmin declare queue --name=user.events --durable=true
