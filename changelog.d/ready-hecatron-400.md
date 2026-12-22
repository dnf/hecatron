- **A per-job time limit in the project's config** (#400): `"timeout"` in
  `.hecatron/config.json` (`"90s"`, `"30m"`, `"1h30m"`, `"0"` for none) sets
  every run job's limit, below `--timeout` and `HECATRON_TIMEOUT` and above
  each job's own history. A job stopped at it is reported as timed out with
  its log path, and the other jobs' results stand, as with `--timeout`.
