<p align="center">
  <img src="https://raw.githubusercontent.com/zhenorzz/goploy/master/docs/images/banner-light.svg" alt="Goploy - Lightweight Web Deployment & Server Operations Platform" />
</p>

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
  <a href="https://github.com/zhenorzz/goploy/blob/master/LICENSE">
    <img src="https://img.shields.io/badge/License-GPLv3-green.svg?style=flat-square" alt="License: GPLv3" />
  </a>
</p>

<p align="center">
  <a href="https://goploy.cn">Website</a> ·
  <a href="https://docs.goploy.cn">Documentation</a> ·
  <a href="https://api-docs.goploy.cn">OpenAPI</a> ·
  <a href="https://demo.goploy.cn">Live Demo</a> ·
  <a href="https://github.com/zhenorzz/goploy/blob/master/docker/Dockerfile">Dockerfile</a>
</p>

**Goploy** (`go + deploy`) is a lightweight, self-hosted web deployment and server operations platform built with Go & Vue 3. It supports Git/SVN/FTP/SFTP release, instant rollback, health monitoring, Web SSH terminal, online SFTP, and second-level cron.

- **Supported Architectures**: `linux/amd64`, `linux/arm64`
- **Default Credentials**: `admin` / `admin!@#` *(change immediately after first login)*

---

## Quick Start

### Option 1: Single Container with SQLite (Fastest)

No external database required. SQLite is enabled automatically when `DB_HOST` is not set and persists to `/opt/goploy/repository/goploy.db`:

```bash
docker run -d \
  --name goploy \
  --restart unless-stopped \
  -p 8080:80 \
  -e TZ=Asia/Shanghai \
  -v goploy_data:/opt/goploy/repository \
  zhenorzz/goploy:latest
```

Open `http://localhost:8080` and sign in with `admin` / `admin!@#`.

### Option 2: Docker Compose with MySQL (Recommended for Production)

Save as `docker-compose.yml` and run `docker compose up -d`:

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
      TZ: Asia/Shanghai
      DB_HOST: mysql
      DB_PORT: "3306"
      DB_USER: root
      DB_USER_PASSWORD: change_me_password
      DB_NAME: goploy
    volumes:
      - goploy_data:/opt/goploy/repository
      # Optional: mount host SSH keys for passwordless deploy
      # - /path/to/.ssh:/root/.ssh

volumes:
  mysql_data:
  goploy_data:
```

Open `http://localhost:8080` and sign in with `admin` / `admin!@#`.

### Option 3: `docker run` (Existing MySQL)

```bash
docker run -d \
  --name goploy \
  --restart unless-stopped \
  -p 8080:80 \
  -e TZ=Asia/Shanghai \
  -e DB_HOST=<your-mysql-host> \
  -e DB_PORT=3306 \
  -e DB_USER=root \
  -e DB_USER_PASSWORD=<your-password> \
  -e DB_NAME=goploy \
  -v /path/to/.ssh:/root/.ssh \
  -v /path/to/repository:/opt/goploy/repository \
  zhenorzz/goploy:latest
```

> Use a reachable host IP or Docker network hostname for `DB_HOST` (`127.0.0.1` inside default bridge networking points to the container itself).

---

## Environment Variables

| Variable | Default | Description |
| --- | --- | --- |
| `DB_TYPE` | `sqlite` (or `mysql` if `DB_HOST` is set) | Database driver: `sqlite` or `mysql` |
| `DB_HOST` | *(required for MySQL)* | MySQL host address |
| `DB_PORT` | `3306` | MySQL port |
| `DB_USER` | *(required for MySQL)* | MySQL username |
| `DB_USER_PASSWORD` | *(required for MySQL)* | MySQL password |
| `DB_NAME` | `/opt/goploy/repository/goploy.db` (SQLite) / `goploy` (MySQL) | SQLite file path or MySQL database name |
| `TZ` | `UTC` | Container timezone for logs and cron (e.g. `Asia/Shanghai`) |
| `DOCKER_HOST_REPOSITORY_PATH` | *(optional)* | Host path mapped to `/opt/goploy/repository`, required when using YAML Docker builds with `/var/run/docker.sock` |

> **Note**: Database environment variables are used on **first startup** to initialize the database (SQLite or MySQL) and write `/opt/goploy/repository/goploy.toml`. To change database settings later, edit `goploy.toml` inside your mounted volume.

---

## Volumes & Networking

- **`/opt/goploy/repository`**: Persists cloned repositories, `goploy.toml`, the SQLite database file (`goploy.db` when using SQLite), and runtime assets.
- **`/root/.ssh`** *(optional)*: Mount your SSH private keys (e.g. `id_rsa` / `id_ed25519`) so Rsync and SSH can connect to target servers. On Windows hosts, see [fixing SSH key permissions](https://stackoverflow.com/questions/9270734/ssh-permissions-are-too-open-error).
- **Custom internal hostnames**: Use `--add-host=git.internal:10.0.0.10` (or `extra_hosts` in Compose) instead of bind-mounting `/etc/hosts`.

---

## Multi-Language Builds (YAML Pipeline)

Keep the Goploy container lightweight without baking Node.js, Go, Maven, or Python into it. Mount the host Docker socket so Goploy's built-in **YAML script mode** runs each build step inside its own ephemeral container:

```yaml
  goploy:
    image: zhenorzz/goploy:latest
    environment:
      # Must match the host path bound to /opt/goploy/repository
      DOCKER_HOST_REPOSITORY_PATH: /data/goploy/repository
    volumes:
      - /data/goploy/repository:/opt/goploy/repository
      - /var/run/docker.sock:/var/run/docker.sock
```

> If you mount the exact same path on host and container (e.g. `/opt/goploy/repository:/opt/goploy/repository`), `DOCKER_HOST_REPOSITORY_PATH` can be omitted.

Then select **`yaml`** as the script mode in your project's **After Pull** script:

```yaml
steps:
  - name: build frontend
    image: node:22-alpine
    env:
      - NODE_ENV=production
    volumes:
      - npm_cache:/root/.npm
    commands:
      - npm ci
      - npm run build

  - name: build backend
    image: golang:1.22-alpine
    env:
      - CGO_ENABLED=0
    volumes:
      - go_mod_cache:/go/pkg/mod
    commands:
      - go build -o app ./cmd/server
```

- Named volumes (like `npm_cache:/root/.npm`) persist dependency caches across builds.
- Local images are reused automatically; set `imageOptions.pullAlways: true` on a step to always pull the latest tag.

---

## Building Locally

```bash
# Default build (amd64)
docker build -t goploy:local -f docker/Dockerfile .

# Optional: use a custom Alpine mirror and/or specific version
docker build \
  --build-arg GOPLOY_VER=v1.19.1 \
  --build-arg ALPINE_MIRROR=mirrors.aliyun.com \
  -t goploy:local \
  -f docker/Dockerfile .
```

---

## Upgrading

Pull the latest image and recreate the container (schema migrations run automatically on startup):

```bash
docker pull zhenorzz/goploy:latest
docker compose up -d
```

---

## Feedback & License

- **Issues & Feature Requests**: [GitHub Issues](https://github.com/zhenorzz/goploy/issues)
- **Source Code**: [zhenorzz/goploy](https://github.com/zhenorzz/goploy)
- **License**: [GPLv3](https://github.com/zhenorzz/goploy/blob/master/LICENSE)
