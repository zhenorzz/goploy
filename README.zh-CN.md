<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./docs/images/banner-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="./docs/images/banner-light.svg" />
    <img src="./docs/images/banner-light.svg" alt="Goploy - 基于 Go + Vue 3 构建的轻量级 Web 代码部署与服务器运维平台" />
  </picture>
</p>

<h3 align="center">基于 Go + Vue 3 构建的轻量级 Web 代码部署与服务器运维平台</h3>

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
  <a href="./README.md">English</a> ·
  <strong>简体中文</strong>
</p>

<p align="center">
  <a href="https://docs.goploy.cn">帮助文档</a> ·
  <a href="https://api-docs.goploy.cn">OpenAPI</a> ·
  <a href="https://demo.goploy.cn">在线演示</a> ·
  <a href="https://hub.docker.com/r/zhenorzz/goploy">Docker Hub</a> ·
  <a href="https://github.com/zhenorzz/goploy/releases">Releases</a>
</p>

> [!IMPORTANT]
> `master` 分支在开发过程中可能处于不稳定或不可用状态。生产环境请通过 [Releases](https://github.com/zhenorzz/goploy/releases) 获取稳定二进制文件，或使用官方 [Docker 镜像](https://hub.docker.com/r/zhenorzz/goploy)。

**Goploy**（`go + deploy`）将代码发布、一键回滚、服务监控和日常服务器运维整合到一个简洁的自托管 Web 平台中，让团队无需维护复杂的 CI/CD 基础设施即可高效交付。

- **在线演示**：[https://demo.goploy.cn](https://demo.goploy.cn)（免登录直达，纯前端交互式沙盒）

---

## 目录

- [为什么选择 Goploy](#为什么选择-goploy)
- [核心特性](#核心特性)
- [效果预览](#效果预览)
- [架构原理](#架构原理)
- [快速开始](#快速开始)
  - [方式一：单容器 SQLite 启动（最快）](#方式一单容器-sqlite-启动最快)
  - [方式二：Docker Compose + MySQL（生产推荐）](#方式二docker-compose--mysql生产推荐)
  - [方式三：Docker（已有 MySQL）](#方式三docker已有-mysql)
  - [方式四：二进制发布包](#方式四二进制发布包)
  - [方式五：从 Tag 源码构建](#方式五从-tag-源码构建)
- [周边生态](#周边生态)
- [本地开发](#本地开发)
  - [技术栈与环境要求](#技术栈与环境要求)
  - [后端开发](#后端开发)
  - [前端开发](#前端开发)
- [如何贡献](#如何贡献)
- [联系方式](#联系方式)
- [Star 趋势](#star-趋势)
- [开源协议](#开源协议)

---

## 为什么选择 Goploy

- **单二进制、低资源占用**：Go 编译单文件部署且内嵌前端静态资源，无需 JVM 或重型调度集群。
- **零侵入发布**：通过标准 SSH、Rsync 或 SFTP 即可发布至 Linux、macOS、Windows 目标服务器，无需在业务机安装客户端（仅需采集主机指标时可选装 [Goploy-Agent](https://github.com/zhenorzz/goploy-agent)）。
- **部署与运维一体化**：在一个界面内完成发布回滚、健康监控、秒级定时任务、在线 SFTP 和带录像回放的 Web 终端，告别多套工具切换。
- **覆盖 IDE 与 AI 生态**：配套 VS Code / JetBrains 插件，以及内置 MCP Server 的 [Goploy-CLI](https://github.com/goploy-devops/goploy-cli)，支持命令行与 AI Agent 直接驱动发布。

---

## 核心特性

### 发布与回滚
- **多源仓库支持**：支持 Git、SVN、FTP、SFTP 以及纯脚本（Empty）项目。
- **多种传输与跨平台部署**：支持 Rsync、SFTP 和自定义传输脚本，支持发布到 Linux、macOS、Windows 服务器。
- **一键发布与极速回滚**：支持软链接（Symlink）原子发布与历史版本保留、串行/并行多机发布，故障时可一键回滚。
- **自动化与钩子脚本**：支持 Webhook 自动触发发布、发布审批流，以及拉取后 / 部署后 / 完成后生命周期脚本和自定义变量。
- **多渠道通知**：内置企业微信、钉钉、飞书与自定义 Webhook 通知。

### 监控与日常运维
- **多维度健康监控**：支持 HTTP 站点、TCP 端口、Ping 存活、进程检查及自定义脚本监控，并支持异常/恢复自动执行脚本。
- **服务器性能监控**：搭配 [Goploy-Agent](https://github.com/zhenorzz/goploy-agent) 实时采集与展示服务器性能指标。
- **Web 终端（Xterm）与录像回放**：浏览器直连 SSH 终端，自动记录操作会话并支持回放审计。
- **在线 SFTP 文件管理**：直接在网页中浏览、上传、下载和管理远程服务器文件。
- **秒级定时任务**：支持精确到秒的服务器定时任务调度。

### 安全与权限治理
- **多命名空间与 RBAC**：按命名空间隔离团队与环境，提供细粒度的基于角色的访问控制。
- **企业级认证防护**：支持 JWT、API Key（`X-API-KEY`）、LDAP 认证、登录验证码及错误次数锁定。
- **完整审计日志**：记录登录日志、操作日志、发布追踪明细与终端会话记录。

---

## 效果预览

### 构建发布中心

![构建发布中心](./docs/images/screenshot-deploy-zh.png)

### 服务器性能监控

![服务器性能监控](./docs/images/screenshot-metrics-zh.png)

| 项目配置管理 | 应用健康监控 |
| :---: | :---: |
| ![项目配置管理](./docs/images/screenshot-project-zh.png) | ![应用健康监控](./docs/images/screenshot-monitor-zh.png) |

- **视频教程**：[环境配置](https://www.zhihu.com/zvideo/1512006837884469248) · [应用配置](https://www.zhihu.com/zvideo/1513073009618952192)

---

## 架构原理

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./docs/images/architecture-zh-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="./docs/images/architecture-zh-light.svg" />
    <img src="./docs/images/architecture-zh-light.svg" alt="Goploy 系统架构图" />
  </picture>
</p>

### 发布生命周期

```mermaid
flowchart LR
    A["触发发布 (Web / Webhook / IDE / MCP)"] --> B["拉取代码 (Git / SVN / FTP / SFTP)"]
    B --> C["拉取后脚本 (编译与打包)"]
    C --> D["分发传输 (Rsync / SFTP / 自定义)"]
    D --> E["软链原子切换与部署后脚本"]
    E --> F["通知与审计 (支持一键回滚)"]
```

---

## 快速开始

Goploy 默认内置 **SQLite**（零外部依赖，开箱即用），同时也支持 **MySQL**（`5.7+` / `8.0+`）以满足高并发生产环境需求。首次启动时会自动初始化数据库表结构并生成 `goploy.toml` 配置文件。

> **默认登录账号**：`admin` / `admin!@#` *（首次登录后请及时修改）*

### 方式一：单容器 SQLite 启动（最快）

无需额外部署数据库。未配置 `DB_HOST` 时，Goploy 会自动在 `/opt/goploy/repository/goploy.db` 初始化 SQLite 数据库：

```bash
docker run -d \
  --name goploy \
  --restart unless-stopped \
  -p 8080:80 \
  -v goploy_data:/opt/goploy/repository \
  zhenorzz/goploy:latest
```

启动完成后浏览器访问 [http://localhost:8080](http://localhost:8080)。

### 方式二：Docker Compose + MySQL（生产推荐）

将以下内容保存为 `docker-compose.yml` 后执行 `docker compose up -d`：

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

启动完成后浏览器访问 [http://localhost:8080](http://localhost:8080)。

### 方式三：Docker（已有 MySQL）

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
> `DB_HOST` 请填写容器可访问的数据库 IP 或 Docker 网络服务名（默认 bridge 网络下 `127.0.0.1` 指向容器自身而非宿主机）。镜像构建细节参考 [docker/Dockerfile](./docker/Dockerfile)。

### 方式四：二进制发布包

1. 前往 [GitHub Releases](https://github.com/zhenorzz/goploy/releases) 下载对应系统的二进制文件。
2. 赋予执行权限（Linux / macOS）并启动：

```bash
chmod +x ./goploy
./goploy
```

> Windows 请运行 `goploy.exe`，macOS 请运行 `goploy.mac`（Apple Silicon 请使用 `goploy_arm64.mac`）。

3. 根据终端中的交互式安装向导选择 SQLite（默认）或 MySQL 并填写监听端口。
4. 浏览器访问 `http://<IP>:<端口>`。

**常用命令行参数**

| 参数 | 说明 |
| --- | --- |
| `--asset-dir <path>` | 指定工作与资源目录（默认 `./`） |
| `-s stop` | 优雅停止正在运行的 Goploy 服务 |
| `-version` | 查看当前版本号 |
| `-help` | 查看所有命令行参数 |

### 方式五：从 Tag 源码构建

需要 **Go >= 1.25.0** 与 **Node.js >= 22.13.0**。

```bash
git clone https://github.com/zhenorzz/goploy.git
cd goploy
git checkout <tag>          # 例如：git checkout v1.19.0

cd web
npm install && npm run build
cd ..

go build -o goploy cmd/server/main.go
```

---

## 周边生态

| 项目 | 说明 |
| --- | --- |
| [Goploy-Agent](https://github.com/zhenorzz/goploy-agent) | 轻量级服务器监控代理，采集 CPU、内存、磁盘、网络等性能指标 |
| [Goploy-CLI](https://github.com/goploy-devops/goploy-cli) | CLI 命令行工具与 MCP 服务端，支持 AI Agent 自动化部署 |
| [Goploy-VSCode](https://github.com/goploy-devops/goploy-vscode) | VS Code 插件，可在插件市场搜索 **Goploy** 安装 |
| [Goploy-JetBrains](https://github.com/goploy-devops/goploy-jetbrains) | JetBrains IDE 插件，可在插件市场搜索 **Goploy** 安装 |

---

## 本地开发

### 技术栈与环境要求

- **后端**：Go（`>= 1.25.0`）、SQLite（默认内置）/ MySQL（`5.7+` / `8.0+`）、Gorilla WebSocket、Koanf（TOML 热重载）
- **前端**：Node.js（`>= 22.13.0`）、Vue 3、TypeScript、Vite、Element Plus、Pinia

### 后端开发

```bash
# 1. 复制并修改配置文件（配置 [db]、[web] 等）
cp goploy.example.toml goploy.toml

# 2. 先编译一次前端静态资源（后端通过 embed 嵌入）
cd web && npm install && npm run build && cd ..

# 3. 启动后端服务
go run cmd/server/main.go --asset-dir=./

# 或使用 Air 热重载（项目根目录已配置 .air.toml）
air
```

### 前端开发

```bash
cd web
npm install

# 编辑 .env.development，将 VITE_APP_PROXY_TARGET 指向后端服务地址
npm run dev          # 启动 Vite 开发服务器
npm run build        # 生产环境构建
npm run typecheck    # TypeScript 类型检查
npm run lint         # ESLint 代码检查
```

---

## 如何贡献

非常欢迎你的参与和贡献！

- 发现 Bug 或有功能建议？欢迎 [提交 Issue](https://github.com/zhenorzz/goploy/issues/new)。
- 希望贡献代码或改进文档？欢迎 Fork 仓库并提交 Pull Request。

---

## 联系方式

- **邮箱**：[zhenorzz@gmail.com](mailto:zhenorzz@gmail.com)
- **官方文档**：[https://docs.goploy.cn](https://docs.goploy.cn)

---

## Star 趋势

<a href="https://star-history.com/#zhenorzz/goploy&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=zhenorzz/goploy&type=Date&theme=dark" />
    <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=zhenorzz/goploy&type=Date" />
    <img alt="Star History Chart" src="https://api.star-history.com/svg?repos=zhenorzz/goploy&type=Date" />
  </picture>
</a>

---

## 开源协议

[GPLv3](./LICENSE) © zhenorzz
