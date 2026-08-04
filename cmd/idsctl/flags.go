package main

import "flag"

var (
	addrFlag  *string
	limitFlag *int
)

// flagSet builds the shared -addr/-limit flags every subcommand accepts.
// A single FlagSet (rather than one per command) keeps `idsctl events
// -addr ... -limit ...` and `idsctl status -addr ...` consistent without
// repeating the flag definitions per command.
func flagSet() *flag.FlagSet {
	fs := flag.NewFlagSet("idsctl", flag.ContinueOnError)
	addrFlag = fs.String("addr", "http://localhost:8090", "idsd API base URL")
	limitFlag = fs.Int("limit", 20, "max rows to print for events/alerts (0 = all)")
	return fs
}
