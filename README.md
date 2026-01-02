# PeeringMon Controller

This Golang code will be a BGP client that will cycle BGP announcements to a defined list of peers and provide the expected state of these BGP routes to a Prometheus exporter.

This is meant to be in conjunction with `peeringmon_exporter` and a Prometheus server to monitor BGP routes for the peering testbed.

Each announcement has the site's configured ID value injected in a BGP community to test for zombie routes.

## Known Issues

Memory leaks: We suggest that if you wish to deploy this, you configure the
peers to not export any routes to the controller as there is a memory leak.
