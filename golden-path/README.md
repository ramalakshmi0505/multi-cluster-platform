# Golden path

A reusable GitHub Actions workflow that any team can call to ship their service
to both clusters, promoting through staging before production. This is the
"build tools to drive CI/CD adoption" part: teams adopt the platform by calling
one workflow instead of writing their own.

A team's own workflow becomes this short:

```yaml
jobs:
  ship:
    uses: ramalakshmi0505/multi-cluster-platform/.github/workflows/golden-path.yml@main
    with:
      service: payments
      image: registry.example.com/payments:${{ github.sha }}
```

Adopting the golden path also means the workload carries the
`platform.golden-path=true` label, which `adoption-cli` counts.
