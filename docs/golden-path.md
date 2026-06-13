# Golden path

A golden path is the supported, low-effort way to do a common task. Here the
task is "ship my service to the platform," and the supported way also gives the
platform team the signal it needs.

A team calls the reusable workflow with their service name and image. The
workflow deploys to staging on both clusters, waits for the rollout, then
deploys to production on both. The team does not write multi-cluster deployment
logic themselves.

Adopting the golden path also means the workload carries the
`platform.golden-path=true` label. `adoption-cli` counts that label across
clusters, so the platform team can see adoption per namespace and help the teams
that are not yet on it. That is how you drive adoption: make the paved path the
easy path, then measure who is on it.
