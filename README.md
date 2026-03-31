# plugin_shell

A [Squadron](https://github.com/mlund01/squadron) plugin that gives agents the ability to execute shell commands. Supports local execution, remote execution over SSH, and execution inside Docker containers.

## Installation

```hcl
plugin "shell" {
  source  = "github.com/mlund01/plugin_shell"
  version = "v0.0.1"
}
```

## Tool: `exec`

Execute a shell command on the configured target.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `command` | string | yes | The shell command to execute |
| `timeout` | integer | no | Timeout in seconds (default: 120, 0 = no timeout) |

## Configuration

The plugin supports three execution modes configured via plugin settings.

### Local (default)

Execute commands on the local machine:

```hcl
plugin "shell" {
  source  = "github.com/mlund01/plugin_shell"
  version = "v0.0.1"
  settings = {
    mode  = "local"
    shell = "bash"   # optional, defaults to bash (unix) or cmd (windows)
  }
}
```

### SSH

Execute commands on a remote host over SSH:

```hcl
plugin "shell" {
  source  = "github.com/mlund01/plugin_shell"
  version = "v0.0.1"
  settings = {
    mode     = "ssh"
    host     = "10.0.0.5"
    user     = "deploy"
    port     = "22"        # optional, default 22
    key_file = "/path/to/key"  # preferred over password
    password = vars.ssh_password  # fallback if no key_file
    shell    = "bash"      # optional
  }
}
```

### Docker

Execute commands inside a running container or a fresh container from an image:

```hcl
# Attach to a running container
plugin "shell" {
  source  = "github.com/mlund01/plugin_shell"
  version = "v0.0.1"
  settings = {
    mode      = "docker"
    container = "my-app"
    shell     = "sh"       # optional, defaults to sh
  }
}

# Create a container from an image
plugin "shell" {
  source  = "github.com/mlund01/plugin_shell"
  version = "v0.0.1"
  settings = {
    mode  = "docker"
    image = "ubuntu:24.04"
  }
}
```

## Usage

Assign the plugin's tools to an agent:

```hcl
agent "ops" {
  model = models.anthropic.claude_sonnet_4
  role  = "DevOps engineer"
  tools = [plugins.shell.all]
}
```

## License

See [LICENSE](LICENSE).
