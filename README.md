```
$ go run ./cmd/gharchive -h
download archives of GitHub events from https://gharchive.org
  -conc int
        maximum number of concurrent downloads (default 5)
  -dir string
        directory for downloaded archives (default "archives")
  -start value
        oldest archive time in YYYY-MM-DD-HH format (default 2026-01-05-16)
  -stop value
        newest archive time in YYYY-MM-DD-HH format (default 2026-01-06-16)
```