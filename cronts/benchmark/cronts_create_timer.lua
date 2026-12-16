local token = assert(os.getenv("CRONTS_TOKEN"), "CRONTS_TOKEN is required")
wrk.method = "POST"
wrk.headers["Content-Type"] = "application/json"
wrk.headers["Authorization"] = "Bearer " .. token
wrk.body = [[{"app":"benchmark","name":"cronts","cron":"0 * * * * * *","notifyHTTPParam":{"url":"http://127.0.0.1:9001/cronts/callback","method":"POST","body":"benchmark"}}]]
