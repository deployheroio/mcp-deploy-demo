# mcp-deploy-demo

A tiny web app used by the DeployHero guide *MCP-driven deployment with GitHub Actions*.

- `/` answers a greeting; `/version` answers the release marker from `VERSION`.
- On a push to `main`, `.github/workflows/deploy.yml` runs the tests and only then asks DeployHero to deploy the commit through [`deployheroio/deploy-action`](https://github.com/deployheroio/deploy-action), with GitHub's OIDC token and no stored secret.
- DeployHero's own push deploys are paused for this project, so CI is the only release path: a commit that fails the test starts no rollout.

MIT licensed.
