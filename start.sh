#!/bin/bash

# Kill any existing processes (try name specific)
pkill -f "master_bin" || true
pkill -f "worker_bin" || true

export PATH=/home/butter-july/.gemini/go_install/go/bin:$PATH

echo "Starting Master Node on :8082..."
./master_bin -p 8082 &
MASTER_PID=$!

sleep 2

echo "Starting Worker Node on :9094..."
./worker_bin -p 9094 -master http://localhost:8082 &
WORKER_PID=$!

echo "GoProbe Platform is running!"
echo "Dashboard: http://localhost:8082"
echo "Press Ctrl+C to stop."

trap "kill $MASTER_PID $WORKER_PID" SIGINT

wait
