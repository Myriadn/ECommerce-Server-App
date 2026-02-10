#!/bin/bash
# for monitoring redis on wsl / linux
# please don't delete ts

echo "=== Redis Session Monitor ==="
echo ""

echo "Main DB (DB 0) - JWT Blacklist:"
redis-cli -n 0 KEYS "blacklist:*"
echo ""

echo "Session DB (DB 1) - Active Sessions:"
redis-cli -n 1 KEYS "session:*"
echo ""

echo "Session Count (DB 1):"
redis-cli -n 1 DBSIZE
echo ""

echo "Blacklist Count (DB 0):"
redis-cli -n 0 DBSIZE
echo ""

echo "Redis Memory:"
redis-cli INFO memory | grep "used_memory_human"
