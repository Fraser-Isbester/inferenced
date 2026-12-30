---
title: Dashboard
description: View spend, limits, requests and artifacts in a browser.
---

```sh
inferenced ui     # http://127.0.0.1:8788
```

It reads the ledger directly, so it works whether or not the gateway is running.
Use `--port` to listen on a different port.

![The dashboard, with one developer near a daily limit, recent pull requests and commits, and spend by model](../../assets/dashboard.png)

The screenshots here are of the running dashboard with sample data. The people, requests and pull
requests are made up.

- **Users and teams** shows spend against each limit. The mark on the bar is where downgrading
  starts and its end is where blocking starts. Click a row to set or remove a limit.
- **AI-produced artifacts** lists the pull requests, commits, issues and releases agents created.
  Click one for the request behind it.
- **Spend by model** covers today, this month or seven days.
- **Live requests** updates every second. Click one to see [what was recorded](../records/).

## Editing limits

Click a user or team to edit its limit.

![A limit open for editing, with its period, amount, and downgrade and block thresholds](../../assets/limit-editor.png)

Saving a limit turns enforcement on and rewrites the config file, which drops any comments in it.
The gateway must be watching the same file. If the two could disagree, name it for both:

```sh
inferenced serve --config ~/.config/inferenced/config.yaml
inferenced ui --config ~/.config/inferenced/config.yaml
```

`inferenced config path` prints the file in use.

The dashboard has no login. It listens only on your own machine; keep it that way.
