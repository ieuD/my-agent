# my-agent

A read-only Go classifier for API change requests. It accepts the OpenSight `agent.v1` envelope and normalizes the model reply to `feature`, `bugfix` or `clarify`. Unexpected labels become `clarify`. It cites the submitted request at `/request`. It has no repository access and performs no code changes.

## Try it

In Agent Studio, submit just the input object.

```json
{"request":"Add a Fahrenheit-to-Celsius HTTP endpoint."}
```

The expected category is `feature`. The platform supplies the model response. To replay that response locally with Go 1.25, run

```sh
go test ./...
echo '{"protocol":"agent.v1","input":{"request":"Add a Fahrenheit-to-Celsius HTTP endpoint."},"reply":"feature"}' | go run .
```

## Publish and import

A push to main runs tests in the build stage and publishes a single Linux/amd64 image to `ghcr.io/ieud/my-agent:sha-<commit>`. Download the **opensight-agent** artifact from the successful [Publish agent run](https://github.com/ieuD/my-agent/actions/workflows/publish.yml). Import its `package.json` in Agent Studio. The package pins the exact image digest. The source file `agent.json` is an unbound template.

The installation must allow this exact repository and support anonymous reads from the registry. GitHub package visibility is managed separately. After independent approval, test on an eligible installation, check the category and evidence, and deploy the same digest on the tested cluster. Increment the version in `agent.json` before importing a changed build under the same agent name.
