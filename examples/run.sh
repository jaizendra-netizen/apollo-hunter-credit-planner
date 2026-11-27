#!/bin/sh
# Every figure here is made up for illustration.
set -e
go run ./cmd/apollo-hunter-credit-planner --matched 3000 --phones 100 --found 3000 --verified 3000 --unknown 400 --billing annual
echo ---
go run ./cmd/apollo-hunter-credit-planner --matched 800 --found 800 --verified 800 --billing monthly --json
