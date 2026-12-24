# QuadBoard Configuration

QuadBoard offers a flexible configuration system. You can configure it using a YAML file, environment variables, or a combination of both.

## Priority Order

Configuration is loaded using the following priority (from highest to lowest):

  - `Environment Variables`: Override all other settings.
  - `YAML File`: Overrides default constants.
  - `Default Constants`: Built-in sensible defaults.

## Validation

QuadBoard refuses to start, and lists every problem found, when the configuration cannot be trusted:

- the configuration file cannot be read (including a `QUADBOARD_CONFIG_FILE` pointing to a missing file) or is not valid YAML;
- an environment variable expecting a number or a boolean has another value (e.g. `QUADBOARD_REFRESH_INTERVAL=30s`);
- a value is out of range: empty `server.address`, timeouts not positive, negative `refresh_interval` or `health.interval`, unknown `logging.level` or `logging.format`;
- `ui.dozzle_url` is not an `http` or `https` URL;
- OIDC is incomplete (see below).

Starting with the defaults instead would drop the `oidc` block and leave the dashboard public.

OIDC is enabled as soon as the YAML file has an `oidc` block, or one of the `QUADBOARD_AUTH_OIDC_*` variables is set to a non-empty value. `issuer`, `client_id` and `base_url` are then required, as is a `secret_key` of at least 32 characters. To disable authentication, remove the `oidc` block entirely.

## Configuration File

By default, QuadBoard will look for a config.yaml file located next to the QuadBoard executable. 

You can specify a custom path for the configuration file by setting the QUADBOARD_CONFIG_FILE environment variable.
Example config.yaml

```yml
base_url: "https://quadboard.example.com"
server:
  address: "0.0.0.0:8080"
  read_timeout: 5
  write_timeout: 10
logging:
  level: "info"
  format: "text"
providers:
  # Seconds between two scans of the Quadlet directories; 0 disables periodic scans
  refresh_interval: 30
  quadlet:
    paths:
      - /etc/containers/systemd/
      - ~/.config/containers/systemd/ # rootless Quadlets
      - /opt/quadboard/quadlets
    # Guess a logo from the container image on cdn.simpleicons.org
    # when neither quadboard.icon nor quadboard.logo is set
    guess_logos: true
health:
  # Seconds between two checks of the applications; 0 disables them
  interval: 30
# Required if OIDC is enabled  
auth:
  secret_key: "change-me-at-least-32-characters-long" # openssl rand -base64 32
  secure: true # Set to false for local HTTP testing
  # Reverse proxies allowed to send Remote-User / Remote-Groups (IPs or CIDRs).
  # Empty (default): these headers are ignored.
  trusted_proxies:
    - 10.89.0.0/24
  oidc:
    issuer: "https://auth.example.com"
    client_id: "quadboard"
    client_secret: "super-secret"
```

## Environment Variables

All environment variables start with the QUADBOARD_ prefix.

### General Configuration

| Variable                      | Description               | Default                |
|-------------------------------|---------------------------|------------------------|	
| QUADBOARD_CONFIG_FILE	        | Path to a custom YAML configuration file.        |	(Checks for config.yaml next to the binary) |
| QUADBOARD_BASE_URL	 | The base URL QuadBoard will use. Required when OIDC is enabled, to build the redirect URL. |	(Empty) |


### Server Configuration

| Variable                      | Description               | Default                |
|-------------------------------|---------------------------|------------------------|	
| QUADBOARD_SERVER_ADDRESS	    | The address and port the HTTP server listens on. |	0.0.0.0:8080 |
| QUADBOARD_SERVER_READ_TIMEOUT	| HTTP read timeout in seconds.                    |	5  |
| QUADBOARD_SERVER_WRITE_TIMEOUT|	HTTP write timeout in seconds.                   | 10  |
  
### Logging Configuration

| Variable                      | Description               | Default                |
|-------------------------------|---------------------------|------------------------|
| QUADBOARD_LOGGING_LEVEL	      | Log level (e.g., debug, info, warn, error).	| info |
| QUADBOARD_LOGGING_FORMAT	    | Log format (e.g., text, json).	            | text |
  
### Providers Configuration

| Variable                      | Description               | Default                |
|-------------------------------|---------------------------|------------------------|	
| QUADBOARD_REFRESH_INTERVAL | Seconds between two scans of the Quadlet directories, so that added, changed or removed Quadlets show up without restarting QuadBoard. `0` disables periodic scans. A scan can also be triggered with `POST /api/v1/catalog/refresh` (at most once every 10 seconds). | `30` |
| QUADBOARD_HEALTH_INTERVAL | Seconds between two checks that the applications answer. `0` disables them. See [Availability](labels.md#availability). | `30` |
| QUADBOARD_QUADLET_PATHS	      | Comma-separated list of directories to scan for Quadlet files. A leading `~` is replaced by the home directory, here and in the YAML file. Missing directories are reported once at startup and picked up as soon as they are created. | /etc/containers/systemd/, ~/.config/containers/systemd/ (`$XDG_CONFIG_HOME/containers/systemd/` when set) |
| QUADBOARD_QUADLET_GUESS_LOGOS | Set to `false` to stop guessing logos from container images on `cdn.simpleicons.org` (e.g. offline hosts). No request is then made to this site. | `true` |
  

> Note: When using QUADBOARD_QUADLET_PATHS, it completely replaces the default paths and the YAML configuration paths.

### Authentication Configuration

| Variable                           | Description               | Default                |
|------------------------------------|---------------------------|------------------------|	
| QUADBOARD_AUTH_SECRET_KEY	         | Secret key used to sign the session cookie (HMAC). Required when OIDC is enabled: at least 32 characters, otherwise QuadBoard refuses to start. Generate one with `openssl rand -base64 32`.	| (Empty) |
| QUADBOARD_AUTH_OIDC_ISSUER	       | The issuer URL of your OIDC provider (e.g., Authelia, Authentik). Setting any `QUADBOARD_AUTH_OIDC_*` variable enables authentication. | (Empty - Auth disabled) |
| QUADBOARD_AUTH_OIDC_CLIENT_ID	     | The Client ID configured in your OIDC provider. Required when OIDC is enabled.	| (Empty) |
| QUADBOARD_AUTH_OIDC_CLIENT_SECRET	 | The Client Secret configured in your OIDC provider. |	(Empty) |
| QUADBOARD_AUTH_TRUSTED_PROXIES | Comma-separated IPs or CIDRs of the reverse proxies allowed to send the `Remote-User` / `Remote-Groups` headers (e.g., `10.89.0.0/24,192.168.1.10`). Headers from any other address are ignored. QuadBoard refuses to start if an entry is invalid. | (Empty - headers ignored) |
| QUADBOARD_AUTH_SECURE | Set to false to allow session cookies over plain HTTP (for local dev only). | true |

### UI Configuration

| Variable                      | Description               | Default                |
|-------------------------------|---------------------------|------------------------|	
| `QUADBOARD_UI_SHOW_ITSELF` | Set to `true` to display the QuadBoard container in the dashboard. | `false` |
| `QUADBOARD_UI_HIDE_UNAUTHORIZED_GROUPS` | Set to `true` to completely hide services the user is not authorized to access (otherwise they are greyed out). | `false` |
| `QUADBOARD_UI_GROUP_LABELS` | Comma-separated key-value pairs to map technical OIDC groups to display names (e.g., `security:Security,infra:Infra`). | *(Empty)* |
| `QUADBOARD_UI_GROUP_BY_DEFAULT` | Set to `true` to show the applications by group when the dashboard opens. | `false` |
| `QUADBOARD_UI_ADMIN_GROUP` | OIDC group of the administrators. Only they see the details of each application (containers, images, Quadlet file), the link to its logs, and the services without a web interface. When OIDC is enabled and this is empty, nobody sees them; without OIDC, everybody does. | *(Empty)* |
| `QUADBOARD_UI_DOZZLE_URL` | Address of [Dozzle](https://dozzle.dev), to link each application to its logs (e.g., `https://dozzle.example.com`). | *(Empty - no link)* |

The same options in the YAML file:

```yml
ui:
  show_self: false
  hide_unauthorized_groups: false
  group_by_default: false
  group_labels:
    infra: "Infrastructure"
  admin_group: "admins"
  dozzle_url: "https://dozzle.example.com"
```

## Docker Configuration

When running QuadBoard inside a container, configuration should generally be provided from outside the image.

The recommended approach is to mount a configuration file:

```bash
docker run \
  -v ./config.yaml:/etc/quadboard/config.yaml:ro \
  -e QUADBOARD_CONFIG_FILE=/etc/quadboard/config.yaml \
  ghcr.io/dokod-fr/quadboard:latest
```

The container image does not contain environment-specific configuration.

This allows the same image to be reused with different:

* OIDC providers
* Quadlet locations
* logging settings
* deployment environments

For production deployments, prefer mounting the configuration file as read-only.
