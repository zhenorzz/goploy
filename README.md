<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./docs/images/banner-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="./docs/images/banner-light.svg" />
    <img src="./docs/images/banner-light.svg" alt="Goploy - Lightweight Web Deployment & Server Operations Platform" />
  </picture>
</p>

<h3 align="center">A lightweight, web-based deployment and server operations platform built with Go & Vue 3</h3>

<p align="center">
  <a href="https://github.com/zhenorzz/goploy/releases">
    <img src="https://img.shields.io/github/v/release/zhenorzz/goploy?style=flat-square&color=blue" alt="Release" />
  </a>
  <a href="https://hub.docker.com/r/zhenorzz/goploy">
    <img src="https://img.shields.io/docker/pulls/zhenorzz/goploy?style=flat-square&color=2496ED" alt="Docker Pulls" />
  </a>
  <a href="https://github.com/zhenorzz/goploy/stargazers">
    <img src="https://img.shields.io/github/stars/zhenorzz/goploy?style=flat-square&color=yellow" alt="GitHub Stars" />
  </a>
  <a href="./go.mod">
    <img src="https://img.shields.io/github/go-mod/go-version/zhenorzz/goploy?style=flat-square&color=00ADD8" alt="Go Version" />
  </a>
  <a href="./LICENSE">
    <img src="https://img.shields.io/badge/License-GPLv3-green.svg?style=flat-square" alt="License: GPLv3" />
  </a>
</p>

<p align="center">
  <strong>English</strong> ·
  <a href="./README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <a href="https://docs.goploy.cn">Documentation</a> ·
  <a href="https://api-docs.goploy.cn">OpenAPI</a> ·
  <a href="https://demo.goploy.cn">Live Demo</a> ·
  <a href="https://hub.docker.com/r/zhenorzz/goploy">Docker Hub</a> ·
  <a href="https://github.com/zhenorzz/goploy/releases">Releases</a>
</p>

> [!IMPORTANT]
> The `master` branch is under active development and may be unstable. For production use, always download binaries from [Releases](https://github.com/zhenorzz/goploy/releases) or use the official [Docker image](https://hub.docker.com/r/zhenorzz/goploy).

**Goploy** (`go + deploy`) streamlines code release, one-click rollback, server monitoring, and everyday operations in a single self-hosted web interface—so your team can ship faster without heavy CI/CD overhead.

- **Live Demo**: [https://demo.goploy.cn](https://demo.goploy.cn) (No login required, interactive frontend sandbox)

---

## Table of Contents

- [Why Goploy?](#why-goploy)
- [Features](#features)
- [Preview](#preview)
- [Architecture](#architecture)
- [Quick Start](#quick-start)
  - [Option 1: Single Container with SQLite (Fastest)](#option-1-single-container-with-sqlite-fastest)
  - [Option 2: Docker Compose with MySQL (Recommended for Production)](#option-2-docker-compose-with-mysql-recommended-for-production)
  - [Option 3: Docker (Existing MySQL)](#option-3-docker-existing-mysql)
  - [Option 4: Prebuilt Binary](#option-4-prebuilt-binary)
  - [Option 5: Build from Tag](#option-5-build-from-tag)
- [Ecosystem](#ecosystem)
- [Development](#development)
  - [Tech Stack & Prerequisites](#tech-stack--prerequisites)
  - [Backend](#backend)
  - [Frontend](#frontend)
- [Contributing](#contributing)
- [Contact](#contact)
- [Star History](#star-history)
- [License](#license)

---

## Why Goploy?

- **Single Binary, Low Footprint**: Compiles into one self-contained binary with embedded frontend assets—no JVM or heavy infrastructure required.
- **Agentless Deployment**: Deploys to Linux, macOS, and Windows servers over standard SSH, Rsync, or SFTP with zero target-side installation (install [Goploy-Agent](https://github.com/zhenorzz/goploy-agent) only if you want host performance metrics).
- **All-in-One Ops**: Combines code release, rollback, health monitoring, second-level cron, online SFTP, and recorded Web SSH terminals in one unified UI.
- **IDE & AI-Ready Ecosystem**: Trigger and manage deployments directly from VS Code, JetBrains IDEs, CLI, or AI agents via the built-in MCP server in [Goploy-CLI](https://github.com/goploy-devops/goploy-cli).

---

## Features

### Deployment & Rollback
- **Multiple Repository Sources**: Supports Git, SVN, FTP, SFTP, and script-only (empty) projects.
- **Flexible File Transfer**: Ships artifacts via Rsync, SFTP, or custom transfer scripts across Linux, macOS, and Windows servers.
- **One-Click Release & Rollback**: Symlink-based atomic releases with configurable backup retention, serial/parallel multi-server deployment, and instant rollback.
- **Automation & Hooks**: Webhook-triggered auto-deployment, release review workflow, and customizable lifecycle hooks (`afterPull`, `afterDeploy`, `deployFinish`) with built-in & custom variables.
- **Notifications**: Built-in alerts for WeCom (WeChat Work), DingTalk, Feishu (Lark), and custom Webhooks.

### Operations & Monitoring
- **Health Monitoring**: Monitor HTTP endpoints, TCP ports, ICMP ping, server processes, and custom shell scripts—with optional auto-recovery scripts on failure/success.
- **Server Metrics**: Real-time host performance monitoring powered by [Goploy-Agent](https://github.com/zhenorzz/goploy-agent).
- **Web Terminal (Xterm) & Recording**: Browser-based SSH terminal with session recording and playback.
- **Online SFTP**: Browse, upload, download, and manage remote server files directly from the web UI.
- **Second-Level Cron**: Schedule recurring server jobs with second-level precision.

### Security & Access Control
- **Multi-Namespace & RBAC**: Isolate environments/teams by namespace with fine-grained role-based permissions.
- **Enterprise Auth**: Supports JWT, API Key (`X-API-KEY`), LDAP authentication, CAPTCHA, and login brute-force lockout.
- **Audit Trails**: Tracks login logs, operation logs, deployment traces, and terminal sessions.

---

## Preview

### Deployment Workspace

![Deployment Workspace](./docs/images/screenshot-deploy-en.png)

### Real-Time Server Metrics

![Server Metrics](./docs/images/screenshot-metrics-en.png)

| Project Management | Health Monitoring |
| :---: | :---: |
| ![Project Management](./docs/images/screenshot-project-en.png) | ![Health Monitoring](./docs/images/screenshot-monitor-en.png) |

---

## Architecture

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./docs/images/architecture-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="./docs/images/architecture-light.svg" />
    <img src="./docs/images/architecture-light.svg" alt="Goploy System Architecture" />
  </picture>
</p>

### Deployment Lifecycle

```mermaid
flowchart LR
    A["Trigger (Web / Webhook / IDE / MCP)"] --> B["Pull Source (Git / SVN / FTP / SFTP)"]
    B --> C["After-Pull Hook (Build & Package)"]
    C --> D["Transfer (Rsync / SFTP / Custom)"]
    D --> E["Atomic Symlink & After-Deploy"]
    E --> F["Notify & Audit (Instant Rollback)"]
```

---

## Quick Start

Goploy works out of the box with embedded **SQLite** (default, zero external database required) and also supports **MySQL** (`5.7+` / `8.0+`) for high-concurrency production setups. On first startup, it automatically initializes the database schema and generates `goploy.toml`.

> **Default Credentials**: `admin` / `admin!@#` *(change immediately after first login)*

### Option 1: Single Container with SQLite (Fastest)

No external database needed. When `DB_HOST` is not set, Goploy automatically initializes SQLite at `/opt/goploy/repository/goploy.db`:

```bash
docker run -d \
  --name goploy \
  --restart unless-stopped \
  -p 8080:80 \
  -v goploy_data:/opt/goploy/repository \
  zhenorzz/goploy:latest
```

Then open [http://localhost:8080](http://localhost:8080).

### Option 2: Docker Compose with MySQL (Recommended for Production)

Save the following as `docker-compose.yml` and run `docker compose up -d`:

```yaml
services:
  mysql:
    image: mysql:8.0
    restart: unless-stopped
    environment:
      MYSQL_ROOT_PASSWORD: change_me_password
      MYSQL_DATABASE: goploy
    volumes:
      - mysql_data:/var/lib/mysql
    healthcheck:
      test: ["CMD", "mysqladmin", "ping", "-h", "localhost"]
      interval: 5s
      timeout: 5s
      retries: 10

  goploy:
    image: zhenorzz/goploy:latest
    restart: unless-stopped
    depends_on:
      mysql:
        condition: service_healthy
    ports:
      - "8080:80"
    environment:
      DB_HOST: mysql
      DB_PORT: "3306"
      DB_USER: root
      DB_USER_PASSWORD: change_me_password
      DB_NAME: goploy
    volumes:
      - goploy_data:/opt/goploy/repository

volumes:
  mysql_data:
  goploy_data:
```

Then open [http://localhost:8080](http://localhost:8080).

### Option 3: Docker (Existing MySQL)

```bash
docker run -d \
  --name goploy \
  --restart unless-stopped \
  -p 8080:80 \
  -e DB_HOST=<your-mysql-host> \
  -e DB_PORT=3306 \
  -e DB_USER=root \
  -e DB_USER_PASSWORD=<your-password> \
  -e DB_NAME=goploy \
  -v /path/to/goploy/repository:/opt/goploy/repository \
  zhenorzz/goploy:latest
```

> [!NOTE]
> Use a reachable host IP or Docker network hostname for `DB_HOST` (in default bridge networking, `127.0.0.1` points to the container itself). See [docker/Dockerfile](./docker/Dockerfile) for build details.

### Option 4: Prebuilt Binary

1. Download the binary for your platform from [GitHub Releases](https://github.com/zhenorzz/goploy/releases).
2. Make it executable (Linux/macOS) and start Goploy:

```bash
chmod +x ./goploy
./goploy
```

> On Windows, run `goploy.exe`; on macOS, run `goploy.mac` (or `goploy_arm64.mac` for Apple Silicon).

3. Follow the interactive setup wizard in your terminal to choose SQLite (default) or MySQL and set the web port.
4. Open `http://<your-ip>:<port>` in your browser.

**Common CLI Flags**

| Flag | Description |
| --- | --- |
| `--asset-dir <path>` | Specify the working/asset directory (default: `./`) |
| `-s stop` | Gracefully stop a running Goploy instance |
| `-version` | Print the current Goploy version |
| `-help` | Show available CLI options |

### Option 5: Build from Tag

Requires **Go >= 1.25.0** and **Node.js >= 22.13.0**.

```bash
git clone https://github.com/zhenorzz/goploy.git
cd goploy
git checkout <tag>          # e.g. git checkout v1.19.0

cd web
npm install && npm run build
cd ..

go build -o goploy cmd/server/main.go
```

---

## Ecosystem

| Project | Description |
| --- | --- |
| [Goploy-Agent](https://github.com/zhenorzz/goploy-agent) | Lightweight agent for monitoring server CPU, memory, disk, and network metrics |
| [Goploy-CLI](https://github.com/goploy-devops/goploy-cli) | CLI tool & MCP server enabling AI agents to trigger and manage deployments |
| [Goploy-VSCode](https://github.com/goploy-devops/goploy-vscode) | Visual Studio Code extension — search **Goploy** in the VS Code Marketplace |
| [Goploy-JetBrains](https://github.com/goploy-devops/goploy-jetbrains) | JetBrains IDE plugin — search **Goploy** in the JetBrains Marketplace |

---

## Development

### Tech Stack & Prerequisites

- **Backend**: Go (`>= 1.25.0`), SQLite (embedded default) / MySQL (`5.7+` / `8.0+`), Gorilla WebSocket, Koanf (TOML hot-reload)
- **Frontend**: Node.js (`>= 22.13.0`), Vue 3, TypeScript, Vite, Element Plus, Pinia

### Backend

```bash
# 1. Copy and edit the configuration file (configure [db], [web], etc.)
cp goploy.example.toml goploy.toml

# 2. Build frontend assets once (embedded by Go)
cd web && npm install && npm run build && cd ..

# 3. Run the backend server
go run cmd/server/main.go --asset-dir=./

# Or run with hot reload using Air (configured via .air.toml)
air
```

### Frontend

```bash
cd web
npm install

# Edit .env.development to point VITE_APP_PROXY_TARGET to your backend server
npm run dev          # Start Vite dev server
npm run build        # Production build
npm run typecheck    # TypeScript type checking
npm run lint         # ESLint check
```

---

## Contributing

Contributions are welcome!

- Found a bug or have a feature request? [Open an Issue](https://github.com/zhenorzz/goploy/issues/new).
- Want to contribute code or docs? Fork the repository and submit a Pull Request.

---

## Contact

- **Email**: [zhenorzz@gmail.com](mailto:zhenorzz@gmail.com)
- **Documentation**: [https://docs.goploy.cn](https://docs.goploy.cn)

---

## Star History

<a href="https://star-history.com/#zhenorzz/goploy&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=zhenorzz/goploy&type=Date&theme=dark" />
    <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=zhenorzz/goploy&type=Date" />
    <img alt="Star History Chart" src="https://api.star-history.com/svg?repos=zhenorzz/goploy&type=Date" />
  </picture>
</a>

---

## License

[GPLv3](./LICENSE) © zhenorzz
