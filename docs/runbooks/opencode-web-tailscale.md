# OpenCode web over Tailscale

Private access to OpenCode from a phone, on any network, using Tailscale Serve.
This does not expose OpenCode to the public internet.

This runbook assumes WSL2. OpenCode and Tailscale both run inside WSL. Do not
install or run Tailscale on Windows.

## First-time setup

### 1. Install and connect Tailscale in WSL

Install Tailscale using the official installer:

```bash
curl -fsSL https://tailscale.com/install.sh | sh
```

Start the daemon and authenticate the WSL node:

```bash
sudo systemctl enable --now tailscaled
sudo tailscale up --accept-dns=false
tailscale status
```

Authenticate the phone in the Tailscale app with the same account and tailnet,
then enable its VPN connection.

### 2. Start OpenCode

From the repository, start OpenCode in one terminal and leave it running:

```bash
cd /home/chelalo/projects/personal/comledge
read -rsp "OpenCode password: " OPENCODE_PASSWORD
printf '\n'
OPENCODE_SERVER_USERNAME=opencode \
OPENCODE_SERVER_PASSWORD="$OPENCODE_PASSWORD" \
opencode web --hostname 127.0.0.1 --port 4096
```

The password is kept in the current shell environment and is not written to
the repository.

### 3. Configure Tailscale Serve

In a second WSL terminal, proxy the private Tailscale HTTPS endpoint to
OpenCode:

```bash
sudo tailscale serve --bg --yes http://127.0.0.1:4096
tailscale serve status
```

Open the HTTPS URL shown by `tailscale serve status` on the phone. Use these
OpenCode credentials when prompted:

```text
Username: opencode
Password: the password entered in step 2
```

## Reconnect

After restarting WSL or the computer, check each part of the connection:

```bash
tailscale status
curl -sI http://127.0.0.1:4096/
tailscale serve status
```

If the Tailscale node is `offline`, restart the daemon and reconnect it:

```bash
sudo systemctl restart tailscaled
sleep 8
sudo tailscale up --accept-dns=false
sleep 15
tailscale status
```

If OpenCode is not listening on port `4096`, start it again using the command
in [Start OpenCode](#2-start-opencode). Leave that terminal running.

If Serve does not show a proxy for `/`, configure it again:

```bash
sudo tailscale serve --bg --yes http://127.0.0.1:4096
tailscale serve status
```

On the phone, enable Tailscale and open the HTTPS URL shown by
`tailscale serve status`.

The connection is ready when the WSL node and the phone are both `online`, and
the phone loads OpenCode after Basic Auth.

## Do not

- Do not use `tailscale funnel`; it would expose OpenCode publicly.
- Do not bind OpenCode to `0.0.0.0`.
- Do not install or run Tailscale on Windows.
- Do not test the `*.ts.net` URL with `curl` inside WSL. With
  `--accept-dns=false`, MagicDNS may not resolve inside WSL even though the
  phone can access the URL through Tailscale.
- Do not store `OPENCODE_SERVER_PASSWORD` in the repository or an `.env` file.

## Common failures

| Symptom | What to do |
|---|---|
| `tailscale status` shows `offline` | Restart `tailscaled`, run `tailscale up --accept-dns=false`, wait 15 seconds, and check the status again. |
| `Could not resolve host: *.ts.net` inside WSL | This can be expected with WSL DNS and `--accept-dns=false`. Test the URL from the phone instead. |
| The phone cannot load the page | Confirm that the phone's Tailscale app is connected to the same account and that both devices are `online`. |
| `401 Unauthorized` from `curl http://127.0.0.1:4096/` | OpenCode is running and protected by authentication. Open the Serve URL in a browser and enter the OpenCode credentials. |
| `tailscale serve status` has no `/` proxy | Run the Serve command from the reconnect section again. |

## Security notes

- Tailscale Serve is private to the tailnet; it is not Tailscale Funnel.
- OpenCode listens only on `127.0.0.1:4096`.
- Never commit passwords, API keys, or private Tailscale credentials.
