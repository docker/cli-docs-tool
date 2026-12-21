# Example

The following example generates all supported documentation formats for a
fictional `docker demo` CLI plugin, using the [Markdown sources](docs/)
for command descriptions and examples.

```console
git clone https://github.com/docker/cli-docs-tool
cd cli-docs-tool/example/
go run .

2026/12/21 15:20:22 INFO: Generating Markdown for "docker demo config get"
2026/12/21 15:20:22 INFO: Generating Markdown for "docker demo config"
2026/12/21 15:20:22 INFO: Generating Markdown for "docker demo create"
2026/12/21 15:20:22 INFO: Skipping Markdown for "docker demo diagnose" (hidden command)
2026/12/21 15:20:22 INFO: Generating Markdown for "docker demo ls"
2026/12/21 15:20:22 INFO: Generating Markdown for "docker demo"
2026/12/21 15:20:22 WARN: docker.md does not exist, skipping Markdown examples for yaml docs
2026/12/21 15:20:22 INFO: Generating YAML for "docker demo config get"
2026/12/21 15:20:22 INFO: Generating YAML for "docker demo config"
2026/12/21 15:20:22 INFO: Generating YAML for "docker demo create"
2026/12/21 15:20:22 INFO: Generating YAML for "docker demo diagnose"
2026/12/21 15:20:22 INFO: Generating YAML for "docker demo ls"
2026/12/21 15:20:22 INFO: Generating YAML for "docker demo"
2026/12/21 15:20:22 WARN: docker.md does not exist, skipping Markdown examples for man docs
2026/12/21 15:20:22 INFO: Generating Man for "docker demo config get"
2026/12/21 15:20:22 INFO: Generating Man for "docker demo config"
2026/12/21 15:20:22 INFO: Generating Man for "docker demo create"
2026/12/21 15:20:22 INFO: Skipping Man for "docker demo diagnose" (hidden command)
2026/12/21 15:20:22 INFO: Generating Man for "docker demo ls"
2026/12/21 15:20:22 INFO: Generating Man for "docker demo"
```

Markdown files in `./docs` are updated in place. Generated YAML files
and man pages will be available in `./generated`.

See [commands.go](commands.go) for the example command tree, and
[demo_create.md](docs/demo_create.md) for an example of the generation
markers, command description, and usage examples.

Run `go test .` to verify that the Markdown files are up to date.
