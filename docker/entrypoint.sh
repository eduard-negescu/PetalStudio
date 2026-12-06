#!/bin/sh
set -eu

if [ "${SEED_ON_START:-true}" = "true" ]; then
	echo "[entrypoint] seeding database (idempotent)…"
	attempts=0
	until /app/seed; do
		attempts=$((attempts + 1))
		if [ "$attempts" -ge 10 ]; then
			echo "[entrypoint] seed did not succeed after $attempts attempts; starting server anyway" >&2
			break
		fi
		sleep 3
	done
fi

exec /app/server
