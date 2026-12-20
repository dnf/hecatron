- **Fixed: `--changed` with two languages in one directory.** With Go and
  Python both at the root, a changed `.py` file selected Go, "in its
  directory", and never Python. Languages sharing a directory now each
  claim their own files there, by their definitions' `detect`,
  `detectSources`, `sourceFiles`, pin and support files, as a directory
  holding other components already did: a `.py` file selects Python, a
  `.go` file Go, and a file none claims selects nothing. `hct status`
  lists changes the same way (#408).
