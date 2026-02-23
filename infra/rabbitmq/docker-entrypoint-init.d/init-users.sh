#!/bin/bash
set -e

echo "Creating users..."

# For dev, all users have admin permissions

# Admin user
rabbitmqctl add_user "$RABBITMQ_ADMIN_USERNAME" "$RABBITMQ_ADMIN_PASSWORD" 2>/dev/null || true
rabbitmqctl set_user_tags "$RABBITMQ_ADMIN_USERNAME" administrator
rabbitmqctl set_permissions -p "/" "$RABBITMQ_ADMIN_USERNAME" ".*" ".*" ".*"

# Auth service user
rabbitmqctl add_user "$AUTH_SERVICE_RABBITMQ_USERNAME" "$AUTH_SERVICE_RABBITMQ_PASSWORD" 2>/dev/null || true
rabbitmqctl set_permissions -p "/" "$AUTH_SERVICE_RABBITMQ_USERNAME" ".*" ".*" ".*"

# Spotify sync service user
rabbitmqctl add_user "$SPOTIFY_SYNC_SERVICE_RABBITMQ_USERNAME" "$SPOTIFY_SYNC_SERVICE_RABBITMQ_PASSWORD" 2>/dev/null || true
rabbitmqctl set_permissions -p "/" "$SPOTIFY_SYNC_SERVICE_RABBITMQ_USERNAME" ".*" ".*" ".*"

# Delete guest user
rabbitmqctl delete_user guest