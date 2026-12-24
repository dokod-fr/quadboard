# QuadBoard Labels

QuadBoard uses a convention-over-configuration approach to gather metadata about your services. It reads standard container labels and specific `quadboard.*` labels from your Podman Quadlet files (`.container` and `.pod`).

## Priority

Labels are evaluated in the following order of priority:

1.  **`quadboard.*` labels**: These are first-class citizens. If present, they always override any other detected value.
2.  **Standard container labels**: If a `quadboard.*` label is not present, QuadBoard will look for standard OCI/Podman labels (e.g., `io.containers.description`).
3.  **Infrastructure detection**: If no label is found, QuadBoard attempts to infer the value (e.g., extracting the URL from Traefik routing rules).

## Supported Labels

You can add these labels to your `.container` or `.pod` files using the `Label=` directive.

### `quadboard.url`
Defines the URL that the dashboard card will link to.
*   **If omitted:** QuadBoard will automatically parse `traefik.http.routers.*.rule` labels. If a `Host(\`example.com\`)` rule is found, the URL will be set to `https://example.com`.
*   **Example:** `Label="quadboard.url=https://my-app.local"`

### `quadboard.description`
A short description of the service displayed on the card.
*   **If omitted:** QuadBoard will look for `io.containers.description` or `org.opencontainers.image.description`.
*   **Example:** `Label="quadboard.description=My favorite home automation tool"`

### `quadboard.icon`
Specifies the name of a [Lucide icon](https://lucide.dev/icons/) to display on the card.
*   **If omitted:** QuadBoard checks for `quadboard.logo`. If neither is found, a default `box` icon is used.
*   **Name:** any icon name from [lucide.dev/icons](https://lucide.dev/icons/), as shown there (`cloud-upload`); `CloudUpload` is accepted too. An unknown name falls back to the `box` icon.
*   **Example:** `Label="quadboard.icon=cloud"` (This will render the cloud icon).

### `quadboard.logo`
Specifies a direct URL to an image (PNG, SVG, etc.) to use as the card's logo.
*   **If omitted:** QuadBoard checks for `quadboard.icon`.
*   **If omitted:** when `quadboard.icon` is not set either, QuadBoard guesses a logo from the container image name on [Simple Icons](https://simpleicons.org) (e.g. `docker.io/library/nextcloud` gives `https://cdn.simpleicons.org/nextcloud`). Disable it with `providers.quadlet.guess_logos: false` or `QUADBOARD_QUADLET_GUESS_LOGOS=false`.
*   **Note:** `quadboard.logo` and `quadboard.icon` are mutually exclusive in the UI, but `quadboard.logo` takes precedence if both are present.
*   **Example:** `Label="quadboard.logo=https://raw.githubusercontent.com/amir20/dozzle/master/assets/logo.svg"`

### `quadboard.group`
Defines the security group and category under which the service will be displayed.

When OIDC authentication is enabled, this value must match the group name declared in your identity provider (e.g., Authelia, Authentik). QuadBoard uses this to grant or restrict access to the service based on the user's groups.

If you want to display a cleaner, human-readable name on the dashboard instead of the raw technical group name, you can map it using the group_labels setting in your UI configuration.

* If omitted: The service is considered public (if auth is enabled) and placed in the "Default" visual group.
* Example: `Label="quadboard.group=security"` (If mapped in config, it will display as "Security & Access" on the dashboard).

### `quadboard.name`
The name displayed on the dashboard.
*   **If omitted:** `ContainerName=` or `PodName=`, then the file name.
*   **Example:** `Label="quadboard.name=FreshRSS"`

### `quadboard.hide`
Leaves out of the dashboard a container or a pod that would otherwise be shown.
*   **If omitted:** the container or pod is shown.
*   **`true`:** the container is hidden; inside a pod, it no longer provides metadata for the pod's card. On a `.pod` file, the pod and all its containers are hidden.
*   **Example:** `Label="quadboard.hide=true"`

## Applications, services and tasks

QuadBoard sorts what it finds, without any label:

| Kind | Rule | Displayed |
|---|---|---|
| Application | Has a URL (`quadboard.url` or a Traefik `Host()` rule) | As an icon that opens the application |
| Service | No URL, starts by itself (`WantedBy=` or `RequiredBy=` in `[Install]`) | In "Services sans interface web", for administrators |
| Task | `Type=oneshot`, or no URL and nothing in `[Install]` (run by a timer or another unit) | Same place, marked "Lancé à la demande" |

A `Type=oneshot` container is always a task, even with a URL. Inside a pod, it is listed in the details of the pod but does not provide its metadata.

Administrators are the members of `ui.admin_group`, see [Configuration](configuration.md#ui-configuration).

## Availability

QuadBoard regularly checks that each application answers, and shows it as "Accessible" or "Injoignable" to every user allowed to open it.

The check goes straight to the container, on its Podman network, using the port given to Traefik:

```ini
Label=traefik.http.services.my-app.loadbalancer.server.port=8080
```

Going through the public address would be misleading: the login page of the reverse proxy may answer for an application that is down.

*   Any answer counts, even an error page or a login page, except 502, 503 and 504.
*   Two failures in a row are needed, so that a restart goes unnoticed.
*   Nothing is displayed when QuadBoard cannot tell: no port label, or no network in common with the application (`Network=`).

## Example Quadlet

Here is a complete example of a `.container` Quadlet file utilizing QuadBoard labels:

```ini
[Unit]
Description=My Custom Application

[Container]
Image=nginx:latest
ContainerName=my-app

# Traefik routing (QuadBoard will automatically detect https://app.local)
Label="traefik.http.routers.my-app.rule=Host(`app.local`)"

# QuadBoard specific overrides
Label="quadboard.description=Production Nginx web server"
Label="quadboard.icon=server"
Label="quadboard.group=Web"

[Install]
WantedBy=multi-user.target
```