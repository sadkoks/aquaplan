#!/usr/bin/env bash
set -euo pipefail
BOOTSTRAP="${1:-localhost:9092}"
for t in aquarium.tank.created aquarium.task.due aquarium.task.completed; do
  /opt/kafka/bin/kafka-topics.sh --bootstrap-server "$BOOTSTRAP" --create --if-not-exists \
    --topic "$t" --partitions 1 --replication-factor 1
done
/opt/kafka/bin/kafka-topics.sh --bootstrap-server "$BOOTSTRAP" --list
