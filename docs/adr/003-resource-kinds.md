# ADR 0003 — Resource Kinds and Administrator Details

- Status: Accepted
- Date: 2026-12-24

## Context

Not every container is an application: VPNs, init containers and periodic jobs have nothing to open in a browser, yet they appeared as cards without a link. Administrators still want to know that they exist, and to see what each application is made of.

`Type=oneshot` alone does not identify tasks: a job started by a timer may be a regular service, and the timer is usually outside the scanned directories.

## Decision

- A `Resource` has a `Kind`: `app` (has a URL), `service` (no URL, started by its `[Install]` section) or `task` (`Type=oneshot`, or no URL and nothing in `[Install]`). Providers set it; no label is needed.
- `quadboard.hide` removes a resource that these rules would show. There is no label to force a kind.
- Containers, images and source file are sent only to the members of `ui.admin_group`, as are services and tasks. The filtering is done by the API, not by the UI.
- Availability is checked with an HTTP request to the container, on its network and with the port of its Traefik labels, not through the reverse proxy. It is kept apart from the catalog: an application that stops answering is not a change of the catalog.
- Memory and CPU usage would need the Podman socket, which gives control over every container; logs are delegated to Dozzle through a link.

## Consequences

- With OIDC, `ui.admin_group` must be set for anybody to see the services without a web interface.
- A container without a URL that is started only by another unit is shown as a task, "run on demand".
- Template instances (`postgres@app.container`) are still ignored, so they are missing from the containers of their pod.
