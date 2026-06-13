# adoption-cli

A small Go tool that reports how widely the platform golden path has been
adopted across clusters. It answers the platform team's recurring question:
which teams are on the paved road, and which are still rolling their own.

It scans the Deployments in each cluster context and counts those carrying the
`platform.golden-path=true` label against the total, per namespace and per
cluster.

```bash
go build -o adoption-cli .
./adoption-cli --contexts primary,secondary
```

Example output:

```
CLUSTER    NAMESPACE   ON GOLDEN PATH  TOTAL  ADOPTION
primary    payments    3               3      100%
primary    search      1               4      25%
secondary  payments    3               3      100%
ALL        *           7               10     70%
```

This is the kind of signal a platform team uses to drive adoption: find the
namespaces with low percentages and help those teams onto the golden path.
