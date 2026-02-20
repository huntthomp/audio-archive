#!/bin/bash
set -e

echo "Creating users..."

# Admin user
rabbitmqctl add_user "$RABBITMQ_ADMIN_USERNAME" "$RABBITMQ_ADMIN_PASSWORD" 2>/dev/null || true
rabbitmqctl set_user_tags "$RABBITMQ_ADMIN_USERNAME" administrator
rabbitmqctl set_permissions -p "/" "$RABBITMQ_ADMIN_USERNAME" ".*" ".*" ".*"

# Auth service user
rabbitmqctl add_user "$AUTH_SERVICE_RABBITMQ_USERNAME" "$AUTH_SERVICE_RABBITMQ_PASSWORD" 2>/dev/null || true
rabbitmqctl set_permissions -p "/" "$AUTH_SERVICE_RABBITMQ_USERNAME" "user\.events" "user\.events" ""


# Delete guest user
rabbitmqctl delete_user guest