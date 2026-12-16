wrk -t50 -c200 -d30s --script=cronts_create_timer.lua --latency "http://127.0.0.1:8998/api/cronts/createTimer"
