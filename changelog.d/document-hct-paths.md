- **Documentation:** [installing hecatron](docs/guide/installing-hecatron.md)
  now lists the paths `hct` reads and writes for install, for running a
  command and for the update check, which are under the installation root,
  and what a sandbox or read-only home must let it read or write. It also
  states what `HECATRON_NO_UPDATE_CHECK=1` stops: the automatic update
  check, its cache write and its request, but not explicit update commands
  or other writes to the installation (#399).
