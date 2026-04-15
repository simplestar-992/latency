#!/bin/bash
# Latency - Network latency monitor
# Ping multiple hosts and show latency

HOSTS="${*:-8.8.8.8 1.1.1.1 google.com}"
COUNT=5

usage() {
    cat << 'EOF'
Latency - Network Latency Monitor
Usage: latency [host1] [host2] ...

Examples:
  latency              Test default hosts
  latency 8.8.8.8      Test single host
  latency 8.8.8.8 1.1.1.1 cloudflare.com
EOF
}

if [ "$1" = "-h" ]; then
    usage
    exit 0
fi

echo "Testing latency to: $HOSTS"
echo "========================================="
printf "%-25s %10s %10s %10s\n" "Host" "Min" "Avg" "Max"
echo "-----------------------------------------"

for host in $HOSTS; do
    result=$(ping -c $COUNT "$host" 2>/dev/null | tail -1)
    min=$(echo "$result" | awk -F'/' '{print $4}')
    avg=$(echo "$result" | awk -F'/' '{print $5}')
    max=$(echo "$result" | awk -F'/' '{print $6}')
    
    if [ -n "$avg" ]; then
        printf "%-25s %10s %10s %10s\n" "$host" "${min}ms" "${avg}ms" "${max}ms"
    else
        printf "%-25s %10s\n" "$host" "TIMEOUT"
    fi
done
