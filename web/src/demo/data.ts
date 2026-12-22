import permission from '@/permission'
import {
  DeployState,
  PublishTraceType,
  type PublishTraceData,
} from '@/api/deploy'
import type {
  ProjectData,
  ProjectFileData,
  ProjectProcessData,
  ProjectTaskData,
} from '@/api/project'
import type {
  ServerData,
  ServerMonitorData,
  ServerNginxData,
  ServerProcessData,
  ServerSFTPFile,
} from '@/api/server'
import type { MonitorData } from '@/api/monitor'
import type { CronData, CronLogData } from '@/api/cron'
import type { NamespaceData, NamespaceUserData } from '@/api/namespace'
import type { PermissionData, RoleData, RolePermissionData } from '@/api/role'
import type { UserData } from '@/api/user'
import type { NotificationData } from '@/api/notification'
import type { TemplateData } from '@/api/template'
import type { CommitData } from '@/api/repository'
import type {
  LoginLogData,
  OperationLogData,
  PublishLogData,
  SftpLogData,
  TerminalLogData,
} from '@/api/log'

export interface VirtualFsNode {
  isDir: boolean
  mode: string
  modTime: string
  content?: string
  children?: Record<string, VirtualFsNode>
}

export function formatNow(offsetSeconds = 0): string {
  const d = new Date(Date.now() + offsetSeconds * 1000)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(
    d.getHours()
  )}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

export const ALL_PERMISSION_IDS: number[] = Object.values(permission)

export function createInitialDemoState() {
  const now = (sec = 0) => formatNow(sec)

  const namespaces: NamespaceData[] = [
    {
      id: 1,
      name: 'goploy-demo',
      userId: 1,
      insertTime: now(-86400 * 60),
      updateTime: now(-86400 * 2),
    },
    {
      id: 2,
      name: 'ecommerce-core',
      userId: 1,
      insertTime: now(-86400 * 30),
      updateTime: now(-86400),
    },
  ]

  const users: UserData[] = [
    {
      id: 1,
      account: 'admin',
      name: 'Admin',
      contact: 'admin@goploy.cn',
      password: '',
      state: 1,
      superManager: 1,
      lastLoginTime: now(-120),
      insertTime: now(-86400 * 90),
      updateTime: now(-3600),
    },
    {
      id: 2,
      account: 'linwei',
      name: 'Lin Wei',
      contact: 'linwei@goploy.cn',
      password: '',
      state: 1,
      superManager: 0,
      lastLoginTime: now(-7200),
      insertTime: now(-86400 * 45),
      updateTime: now(-86400),
    },
    {
      id: 3,
      account: 'chenxi',
      name: 'Chen Xi',
      contact: 'chenxi@goploy.cn',
      password: '',
      state: 1,
      superManager: 0,
      lastLoginTime: now(-18000),
      insertTime: now(-86400 * 30),
      updateTime: now(-86400 * 2),
    },
    {
      id: 4,
      account: 'zhouyu',
      name: 'Zhou Yu',
      contact: 'zhouyu@goploy.cn',
      password: '',
      state: 1,
      superManager: 0,
      lastLoginTime: now(-86400),
      insertTime: now(-86400 * 15),
      updateTime: now(-86400 * 3),
    },
  ]

  const roles: RoleData[] = [
    {
      id: 1,
      name: 'manager',
      description: 'Full namespace management & deployment permissions',
      insertTime: now(-86400 * 90),
      updateTime: now(-86400 * 10),
    },
    {
      id: 2,
      name: 'developer',
      description: 'Deploy bound projects, view logs & inspect servers',
      insertTime: now(-86400 * 90),
      updateTime: now(-86400 * 5),
    },
  ]

  const permissions: PermissionData[] = Object.entries(permission).map(
    ([name, id], idx) => ({
      id,
      pid:
        id <= 6 || id === 74
          ? id === 1
            ? 0
            : 1
          : id <= 22 || id === 86 || id === 87
          ? id === 7
            ? 0
            : 7
          : id <= 42 || (id >= 69 && id <= 84)
          ? id === 23
            ? 0
            : 23
          : id <= 50 || id === 85
          ? id === 43
            ? 0
            : 43
          : id <= 55
          ? id === 51
            ? 0
            : 51
          : id === 56
          ? 0
          : 56,
      name,
      sort: idx + 1,
      description: name,
      insertTime: now(-86400 * 90),
      updateTime: now(-86400 * 90),
    })
  )

  const rolePermissions: Record<number, RolePermissionData[]> = {
    1: ALL_PERMISSION_IDS.map((permissionId, i) => ({
      id: i + 1,
      roleId: 1,
      permissionId,
    })),
    2: [
      permission.Deploy,
      permission.ShowDeployPage,
      permission.GetBindDeployList,
      permission.DeployDetail,
      permission.DeployProject,
      permission.DeployRollback,
      permission.Project,
      permission.ShowProjectPage,
      permission.GetBindProjectList,
      permission.Server,
      permission.ShowServerPage,
      permission.ShowTerminalPage,
      permission.ShowSftpFilePage,
      permission.Log,
      permission.ShowPublishLogPage,
    ].map((permissionId, i) => ({
      id: 1000 + i,
      roleId: 2,
      permissionId,
    })),
  }

  const namespaceUsers: NamespaceUserData[] = [
    {
      id: 1,
      namespaceId: 1,
      namespaceName: 'goploy-demo',
      userId: 1,
      userName: 'Admin',
      roleId: 0,
      roleName: 'super-manager',
      insertTime: now(-86400 * 60),
      updateTime: now(-86400 * 60),
    },
    {
      id: 2,
      namespaceId: 1,
      namespaceName: 'goploy-demo',
      userId: 2,
      userName: 'Lin Wei',
      roleId: 1,
      roleName: 'manager',
      insertTime: now(-86400 * 40),
      updateTime: now(-86400 * 40),
    },
    {
      id: 3,
      namespaceId: 1,
      namespaceName: 'goploy-demo',
      userId: 3,
      userName: 'Chen Xi',
      roleId: 2,
      roleName: 'developer',
      insertTime: now(-86400 * 25),
      updateTime: now(-86400 * 25),
    },
    {
      id: 4,
      namespaceId: 2,
      namespaceName: 'ecommerce-core',
      userId: 1,
      userName: 'Admin',
      roleId: 0,
      roleName: 'super-manager',
      insertTime: now(-86400 * 30),
      updateTime: now(-86400 * 30),
    },
  ]

  const servers: (ServerData & { osInfo: string })[] = [
    {
      id: 1,
      label: 'prod-gateway-01(Shanghai Primary)',
      name: 'prod-gateway-01',
      os: 'linux',
      osInfo: 'Ubuntu 22.04.4 LTS|8|16777216',
      ip: '10.0.10.21',
      port: 22,
      owner: 'root',
      path: '/root/.ssh/id_rsa',
      password: '',
      jumpIP: '',
      jumpPort: 0,
      jumpOwner: '',
      jumpPath: '',
      jumpPassword: '',
      namespaceId: 1,
      description: 'Shanghai Primary',
      state: 1,
      insertTime: now(-86400 * 50),
      updateTime: now(-3600),
    },
    {
      id: 2,
      label: 'prod-gateway-02(Shanghai Standby)',
      name: 'prod-gateway-02',
      os: 'linux',
      osInfo: 'Ubuntu 22.04.4 LTS|8|16777216',
      ip: '10.0.10.22',
      port: 22,
      owner: 'root',
      path: '/root/.ssh/id_rsa',
      password: '',
      jumpIP: '',
      jumpPort: 0,
      jumpOwner: '',
      jumpPath: '',
      jumpPassword: '',
      namespaceId: 1,
      description: 'Shanghai Standby',
      state: 1,
      insertTime: now(-86400 * 50),
      updateTime: now(-7200),
    },
    {
      id: 3,
      label: 'staging-app-01(Hangzhou Pre-release)',
      name: 'staging-app-01',
      os: 'linux',
      osInfo: 'CentOS 7.9|4|8388608',
      ip: '10.0.20.11',
      port: 22,
      owner: 'deploy',
      path: '/home/deploy/.ssh/id_ed25519',
      password: '',
      jumpIP: '120.26.18.9',
      jumpPort: 2222,
      jumpOwner: 'bastion',
      jumpPath: '/root/.ssh/bastion_key',
      jumpPassword: '',
      namespaceId: 1,
      description: 'Hangzhou Pre-release',
      state: 1,
      insertTime: now(-86400 * 35),
      updateTime: now(-14400),
    },
    {
      id: 4,
      label: 'dev-sandbox-01(Shenzhen CI)',
      name: 'dev-sandbox-01',
      os: 'linux',
      osInfo: 'Ubuntu 24.04 LTS|4|8388608',
      ip: '10.0.30.15',
      port: 22,
      owner: 'deploy',
      path: '/home/deploy/.ssh/id_ed25519',
      password: '',
      jumpIP: '',
      jumpPort: 0,
      jumpOwner: '',
      jumpPath: '',
      jumpPassword: '',
      namespaceId: 1,
      description: 'Shenzhen CI',
      state: 1,
      insertTime: now(-86400 * 20),
      updateTime: now(-43200),
    },
  ]

  const projects: ProjectData[] = [
    {
      id: 1,
      namespaceId: 1,
      userId: 1,
      name: 'goploy-gateway',
      repoType: 'git',
      url: 'https://github.com/zhenorzz/goploy.git',
      path: '/data/www/goploy-gateway',
      environment: 1,
      branch: 'master',
      label: 'Go,Gateway',
      symlinkPath: '/data/releases/goploy-gateway',
      symlinkBackupNumber: 5,
      review: 0,
      reviewURL: '',
      script: {
        afterPull: {
          mode: 'bash',
          content:
            '#!/usr/bin/env bash\nset -e\necho "Building ${PROJECT_NAME} (${COMMIT_SHORT_ID}) in ${DEPLOY_MODE} mode..."\nCGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o bin/gateway ./cmd/gateway\nls -lh bin/gateway\n',
        },
        afterDeploy: {
          mode: 'bash',
          content:
            '#!/usr/bin/env bash\nsudo systemctl reload-or-restart goploy-gateway\nsudo systemctl is-active goploy-gateway\n',
        },
        deployFinish: {
          mode: 'bash',
          content:
            '#!/usr/bin/env bash\ncurl -fsS http://127.0.0.1:8080/healthz\n',
        },
        customVariables: [
          {
            name: 'DEPLOY_MODE',
            value: 'rolling,canary,blue-green',
            type: 'select',
          },
          {
            name: 'BUILD_TAG',
            value: 'v1.19.1',
            type: 'string',
          },
        ],
      },
      transferType: 'rsync',
      transferOption: '-rtv --exclude .git --delete',
      deployServerMode: 'serial',
      autoDeploy: 1,
      publisherId: 1,
      publisherName: 'Admin',
      publishExt: JSON.stringify({
        branch: 'master',
        commit: '170b53f8a92c4e1b08d63f1e5a92c8d1b4e70a3c',
        message: 'feat(gateway): add adaptive circuit breaker metrics',
      }),
      deployState: DeployState.Success,
      lastPublishToken: 'demo-token-p1-latest',
      notifyType: 2,
      notifyTarget: 'https://oapi.dingtalk.com/robot/send?access_token=demo',
      serverIds: [1, 2],
      userIds: [1, 2, 3],
      state: 1,
      insertTime: now(-86400 * 40),
      updateTime: now(-420),
    },
    {
      id: 2,
      namespaceId: 1,
      userId: 1,
      name: 'goploy-console',
      repoType: 'git',
      url: 'https://github.com/zhenorzz/goploy.git',
      path: '/data/www/goploy-console',
      environment: 1,
      branch: 'main',
      label: 'Vue3,Frontend',
      symlinkPath: '/data/releases/goploy-console',
      symlinkBackupNumber: 5,
      review: 0,
      reviewURL: '',
      script: {
        afterPull: {
          mode: 'bash',
          content:
            '#!/usr/bin/env bash\nset -e\ncd web\nnpm ci --prefer-offline\nnpm run build\n',
        },
        afterDeploy: {
          mode: 'bash',
          content:
            '#!/usr/bin/env bash\nsudo nginx -t && sudo nginx -s reload\n',
        },
        deployFinish: { mode: '', content: '' },
        customVariables: [
          { name: 'NODE_ENV', value: 'production,staging', type: 'select' },
        ],
      },
      transferType: 'rsync',
      transferOption: '-rtv --exclude node_modules --exclude .git',
      deployServerMode: 'parallel',
      autoDeploy: 1,
      publisherId: 2,
      publisherName: 'Lin Wei',
      publishExt: JSON.stringify({
        branch: 'main',
        commit: '3a1b29d6f40c8b21a5e7d0c94f82e3b1c7a69d02',
        message: 'fix(deploy): center dialogs and add fullscreen log viewer',
      }),
      deployState: DeployState.Success,
      lastPublishToken: 'demo-token-p2-latest',
      notifyType: 3,
      notifyTarget: 'https://open.feishu.cn/open-apis/bot/v2/hook/demo',
      serverIds: [1, 2],
      userIds: [1, 2],
      state: 1,
      insertTime: now(-86400 * 35),
      updateTime: now(-1800),
    },
    {
      id: 3,
      namespaceId: 1,
      userId: 2,
      name: 'order-service',
      repoType: 'git',
      url: 'https://github.com/goploy-devops/order-service.git',
      path: '/data/www/order-service',
      environment: 2,
      branch: 'release/v2.4',
      label: 'Go,Microservice',
      symlinkPath: '/data/releases/order-service',
      symlinkBackupNumber: 3,
      review: 1,
      reviewURL: '',
      script: {
        afterPull: {
          mode: 'bash',
          content:
            '#!/usr/bin/env bash\ngo test ./internal/order/...\ngo build -o order-srv ./cmd/server\n',
        },
        afterDeploy: {
          mode: 'bash',
          content: '#!/usr/bin/env bash\nsupervisorctl restart order-service\n',
        },
        deployFinish: { mode: '', content: '' },
        customVariables: [],
      },
      transferType: 'sftp',
      transferOption: '',
      deployServerMode: 'serial',
      autoDeploy: 0,
      publisherId: 2,
      publisherName: 'Lin Wei',
      publishExt: JSON.stringify({
        branch: 'release/v2.4',
        commit: '9c4e18b2d7a3605f11e8c4b9a2d5e7f3018b6a44',
        message: 'feat(cart): add flash-sale inventory lock pre-check',
      }),
      deployState: DeployState.Success,
      lastPublishToken: 'demo-token-p3-latest',
      notifyType: 1,
      notifyTarget: 'https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=demo',
      serverIds: [3],
      userIds: [1, 2, 3],
      state: 1,
      insertTime: now(-86400 * 28),
      updateTime: now(-5400),
    },
    {
      id: 4,
      namespaceId: 1,
      userId: 3,
      name: 'payment-worker',
      repoType: 'git',
      url: 'https://github.com/goploy-devops/payment-worker.git',
      path: '/data/www/payment-worker',
      environment: 3,
      branch: 'develop',
      label: 'Go,Microservice',
      symlinkPath: '',
      symlinkBackupNumber: 0,
      review: 0,
      reviewURL: '',
      script: {
        afterPull: {
          mode: 'bash',
          content:
            '#!/usr/bin/env bash\ngo test -race ./...\ngo build -o payment-worker .\n',
        },
        afterDeploy: {
          mode: 'bash',
          content: '#!/usr/bin/env bash\nsystemctl restart payment-worker\n',
        },
        deployFinish: { mode: '', content: '' },
        customVariables: [
          { name: 'STRIPE_SANDBOX', value: 'true,false', type: 'select' },
        ],
      },
      transferType: 'rsync',
      transferOption: '-rtv --exclude .git',
      deployServerMode: 'serial',
      autoDeploy: 0,
      publisherId: 3,
      publisherName: 'Chen Xi',
      publishExt: JSON.stringify({
        branch: 'develop',
        commit: '7f2a89c1e5b43d609a1c8e2f4b7d9a3e5c1f8b20',
        message: 'refactor(settlement): migrate webhook signature verification',
      }),
      deployState: DeployState.Fail,
      lastPublishToken: 'demo-token-p4-fail',
      notifyType: 3,
      notifyTarget: 'https://open.feishu.cn/open-apis/bot/v2/hook/demo',
      serverIds: [3, 4],
      userIds: [1, 3],
      state: 1,
      insertTime: now(-86400 * 20),
      updateTime: now(-3100),
    },
    {
      id: 5,
      namespaceId: 1,
      userId: 1,
      name: 'analytics-pipeline',
      repoType: 'git',
      url: 'https://github.com/goploy-devops/analytics-pipeline.git',
      path: '/data/www/analytics-pipeline',
      environment: 4,
      branch: 'feat/clickhouse',
      label: 'Go,Data',
      symlinkPath: '',
      symlinkBackupNumber: 0,
      review: 0,
      reviewURL: '',
      script: {
        afterPull: {
          mode: 'python',
          content:
            "import os\nprint(f\"Preparing pipeline {os.environ.get('PROJECT_NAME', 'analytics')}\")\n",
        },
        afterDeploy: { mode: '', content: '' },
        deployFinish: { mode: '', content: '' },
        customVariables: [],
      },
      transferType: 'rsync',
      transferOption: '-rtv --exclude .git --exclude __pycache__',
      deployServerMode: 'serial',
      autoDeploy: 0,
      publisherId: 1,
      publisherName: 'Admin',
      publishExt: JSON.stringify({
        branch: 'feat/clickhouse',
        commit: '5d8e41a9c3b27f60e1d4a8c5b9f2e6a1d3c7b809',
        message: 'perf(ingest): batch insert ClickHouse metrics every 500ms',
      }),
      deployState: DeployState.Success,
      lastPublishToken: 'demo-token-p5-latest',
      notifyType: 0,
      notifyTarget: '',
      serverIds: [4],
      userIds: [1, 4],
      state: 1,
      insertTime: now(-86400 * 12),
      updateTime: now(-9600),
    },
    {
      id: 6,
      namespaceId: 1,
      userId: 1,
      name: 'docs-portal',
      repoType: 'git',
      url: 'https://github.com/goploy-devops/goploy-doc.git',
      path: '/data/www/docs-portal',
      environment: 1,
      branch: 'master',
      label: 'Frontend',
      symlinkPath: '',
      symlinkBackupNumber: 0,
      review: 0,
      reviewURL: '',
      script: {
        afterPull: { mode: '', content: '' },
        afterDeploy: { mode: '', content: '' },
        deployFinish: { mode: '', content: '' },
        customVariables: [],
      },
      transferType: 'rsync',
      transferOption: '-rtv --exclude .git',
      deployServerMode: 'parallel',
      autoDeploy: 0,
      publisherId: 0,
      publisherName: '',
      publishExt: '',
      deployState: DeployState.Uninitialized,
      lastPublishToken: '',
      notifyType: 0,
      notifyTarget: '',
      serverIds: [1],
      userIds: [1, 2],
      state: 1,
      insertTime: now(-86400 * 3),
      updateTime: now(-86400 * 3),
    },
  ]

  const sampleDiff = [
    'diff --git a/internal/gateway/breaker.go b/internal/gateway/breaker.go',
    'index 4b21c8a..9d7f3e2 100644',
    '--- a/internal/gateway/breaker.go',
    '+++ b/internal/gateway/breaker.go',
    '@@ -38,9 +38,14 @@ func (b *Breaker) Allow(route string) error {',
    ' \tstate := b.snapshot(route)',
    '-\tif state.ErrorRate > 0.5 {',
    '-\t\treturn ErrCircuitOpen',
    '+\tif state.Samples >= b.minSamples && state.ErrorRate > b.threshold {',
    '+\t\tb.metrics.Trips.WithLabelValues(route).Inc()',
    '+\t\treturn fmt.Errorf("%w: route=%s rate=%.2f", ErrCircuitOpen, route, state.ErrorRate)',
    ' \t}',
    '+\tb.metrics.Allowed.WithLabelValues(route).Inc()',
    ' \treturn nil',
    ' }',
  ].join('\n')

  const sampleBuildLog = [
    '[goploy] Initializing build workspace /var/lib/goploy/repository/project_1',
    '[goploy] Using Go toolchain go1.22.5 linux/amd64',
    'Building goploy-gateway (170b53f) in rolling mode...',
    'go: downloading github.com/prometheus/client_golang v1.20.4',
    'go: downloading golang.org/x/sync v0.8.0',
    'compiling internal/config',
    'compiling internal/gateway',
    'compiling internal/middleware',
    'compiling internal/metrics',
    'compiling cmd/gateway',
    'running unit tests...',
    'ok  \tgoploy/internal/gateway\t0.142s\tcoverage: 86.4% of statements',
    'ok  \tgoploy/internal/middleware\t0.089s\tcoverage: 91.2% of statements',
    'linking binary bin/gateway (strip debug symbols -s -w)',
    '-rwxr-xr-x 1 root root 18.4M Dec 18 20:51 bin/gateway',
    '[goploy] Artifact checksum sha256: 8f9c2a1d4e7b603c5f12a8e9d0c4b7f6e2a1d3c8',
    '[goploy] Build stage finished in 4.21s (exit code 0)',
  ].join('\n')

  const sampleRsyncLog = [
    'sending incremental file list',
    'bin/',
    'bin/gateway',
    'config/routes.yaml',
    'config/breaker.yaml',
    '',
    'sent 19,294,812 bytes  received 112 bytes  38,589,848.00 bytes/sec',
    'total size is 19,291,040  speedup is 1.00',
    '[goploy] Linked /data/www/goploy-gateway -> /data/releases/goploy-gateway/demo-token-p1-latest',
  ].join('\n')

  const sampleAfterDeployLog = [
    '[systemd] Reloading goploy-gateway.service...',
    '[systemd] Active: active (running) since Fri 2026-12-18 20:51:16 CST; 1s ago',
    '[gateway] Listening on :8080 (TLS 1.3 enabled, workers=8)',
    'active',
  ].join('\n')

  const sampleHealthLog = [
    '{"status":"ok","version":"v1.19.1","uptime":"2s","checks":{"mysql":"up","redis":"up"}}',
  ].join('\n')

  const sampleFailLog = [
    '=== RUN   TestVerifyWebhookSignature',
    '=== RUN   TestVerifyWebhookSignature/expired_timestamp',
    '    webhook_test.go:84: expected ErrTimestampExpired, got <nil>',
    '--- FAIL: TestVerifyWebhookSignature (0.01s)',
    '    --- FAIL: TestVerifyWebhookSignature/expired_timestamp (0.00s)',
    'FAIL',
    'FAIL\tgoploy/internal/settlement\t0.194s',
    'exit status 1',
  ].join('\n')

  const traceDetails: Record<number, string> = {
    102: sampleBuildLog,
    103: sampleRsyncLog,
    104: sampleAfterDeployLog,
    105: sampleRsyncLog.replace('10.0.10.21', '10.0.10.22'),
    106: sampleAfterDeployLog,
    107: sampleHealthLog,
    112: sampleBuildLog.replace('170b53f', '8c2e91d'),
    113: sampleRsyncLog,
    202: [
      'vite v8.4.4 building for production...',
      'transforming (412 modules)...',
      '✓ 412 modules transformed.',
      'dist/index.html                  0.82 kB │ gzip:  0.46 kB',
      'dist/assets/index-D4x8K1mP.css  68.14 kB │ gzip: 11.20 kB',
      'dist/assets/elementUI-B7mQ.js  512.40 kB │ gzip: 148.90 kB',
      'dist/assets/index-C9pL2vR8.js  318.22 kB │ gzip: 102.45 kB',
      '✓ built in 6.42s',
    ].join('\n'),
    203: 'sending incremental file list\ndist/index.html\ndist/assets/index-C9pL2vR8.js\nsent 1,420,910 bytes  received 94 bytes\nnginx: configuration file /etc/nginx/nginx.conf test is successful',
    302: 'ok  \tgoploy/internal/order\t0.218s\nBuilt order-srv (14.2M)',
    303: 'Uploaded order-srv via SFTP to 10.0.20.11:/data/releases/order-service\norder-service: stopped\norder-service: started',
    402: sampleFailLog,
    502: 'Preparing pipeline analytics-pipeline\nValidated ClickHouse schema migrations (3 tables)\nOK',
    503: 'sending incremental file list\npipeline/worker.py\nsent 48,120 bytes  received 42 bytes',
  }

  const publishTraces: PublishTraceData[] = [
    // Project 1 - Latest
    {
      id: 101,
      token: 'demo-token-p1-latest',
      projectId: 1,
      projectName: 'goploy-gateway',
      detail: '',
      state: 1,
      publisherId: 1,
      publisherName: 'Admin',
      type: PublishTraceType.Pull,
      ext: JSON.stringify({
        branch: 'origin/master',
        commit: '170b53f8a92c4e1b08d63f1e5a92c8d1b4e70a3c',
        message: 'feat(gateway): add adaptive circuit breaker metrics',
        author: 'Admin',
        timestamp: Math.floor((Date.now() - 480000) / 1000),
        diff: sampleDiff,
      }),
      serverName: '',
      insertTime: now(-435),
      updateTime: now(-432),
    },
    {
      id: 102,
      token: 'demo-token-p1-latest',
      projectId: 1,
      projectName: 'goploy-gateway',
      detail: '',
      state: 1,
      publisherId: 1,
      publisherName: 'Admin',
      type: PublishTraceType.AfterPull,
      ext: JSON.stringify({
        script: projects[0].script.afterPull.content,
      }),
      serverName: '',
      insertTime: now(-432),
      updateTime: now(-426),
    },
    {
      id: 103,
      token: 'demo-token-p1-latest',
      projectId: 1,
      projectName: 'goploy-gateway',
      detail: '',
      state: 1,
      publisherId: 1,
      publisherName: 'Admin',
      type: PublishTraceType.Deploy,
      ext: JSON.stringify({
        command:
          '/usr/bin/rsync -rtv --exclude .git --delete -e "ssh -p 22" /var/lib/goploy/repository/project_1/ root@10.0.10.21:/data/releases/goploy-gateway/demo-token-p1-latest/',
      }),
      serverName: 'prod-gateway-01(10.0.10.21)',
      insertTime: now(-426),
      updateTime: now(-424),
    },
    {
      id: 104,
      token: 'demo-token-p1-latest',
      projectId: 1,
      projectName: 'goploy-gateway',
      detail: '',
      state: 1,
      publisherId: 1,
      publisherName: 'Admin',
      type: PublishTraceType.AfterDeploy,
      ext: JSON.stringify({
        script: projects[0].script.afterDeploy.content,
      }),
      serverName: 'prod-gateway-01(10.0.10.21)',
      insertTime: now(-424),
      updateTime: now(-422),
    },
    {
      id: 105,
      token: 'demo-token-p1-latest',
      projectId: 1,
      projectName: 'goploy-gateway',
      detail: '',
      state: 1,
      publisherId: 1,
      publisherName: 'Admin',
      type: PublishTraceType.Deploy,
      ext: JSON.stringify({
        command:
          '/usr/bin/rsync -rtv --exclude .git --delete -e "ssh -p 22" /var/lib/goploy/repository/project_1/ root@10.0.10.22:/data/releases/goploy-gateway/demo-token-p1-latest/',
      }),
      serverName: 'prod-gateway-02(10.0.10.22)',
      insertTime: now(-422),
      updateTime: now(-421),
    },
    {
      id: 106,
      token: 'demo-token-p1-latest',
      projectId: 1,
      projectName: 'goploy-gateway',
      detail: '',
      state: 1,
      publisherId: 1,
      publisherName: 'Admin',
      type: PublishTraceType.AfterDeploy,
      ext: JSON.stringify({
        script: projects[0].script.afterDeploy.content,
      }),
      serverName: 'prod-gateway-02(10.0.10.22)',
      insertTime: now(-421),
      updateTime: now(-420),
    },
    {
      id: 107,
      token: 'demo-token-p1-latest',
      projectId: 1,
      projectName: 'goploy-gateway',
      detail: '',
      state: 1,
      publisherId: 1,
      publisherName: 'Admin',
      type: PublishTraceType.DeployFinish,
      ext: JSON.stringify({
        script: projects[0].script.deployFinish.content,
      }),
      serverName: '',
      insertTime: now(-420),
      updateTime: now(-419),
    },
    // Project 1 - Previous deploy (so rollback & timeline switching work!)
    {
      id: 111,
      token: 'demo-token-p1-prev',
      projectId: 1,
      projectName: 'goploy-gateway',
      detail: '',
      state: 1,
      publisherId: 2,
      publisherName: 'Lin Wei',
      type: PublishTraceType.Pull,
      ext: JSON.stringify({
        branch: 'origin/master',
        commit: '8c2e91d4a7b53f0192e6c8d3a1f4b7e90c2a5d11',
        message: 'perf(proxy): reuse upstream HTTP/2 connection pool',
        author: 'Lin Wei',
        timestamp: Math.floor((Date.now() - 18000000) / 1000),
        diff: sampleDiff,
      }),
      serverName: '',
      insertTime: now(-17900),
      updateTime: now(-17896),
    },
    {
      id: 112,
      token: 'demo-token-p1-prev',
      projectId: 1,
      projectName: 'goploy-gateway',
      detail: '',
      state: 1,
      publisherId: 2,
      publisherName: 'Lin Wei',
      type: PublishTraceType.AfterPull,
      ext: JSON.stringify({
        script: projects[0].script.afterPull.content,
      }),
      serverName: '',
      insertTime: now(-17896),
      updateTime: now(-17890),
    },
    {
      id: 113,
      token: 'demo-token-p1-prev',
      projectId: 1,
      projectName: 'goploy-gateway',
      detail: '',
      state: 1,
      publisherId: 2,
      publisherName: 'Lin Wei',
      type: PublishTraceType.Deploy,
      ext: JSON.stringify({
        command:
          '/usr/bin/rsync -rtv --exclude .git root@10.0.10.21:/data/releases/goploy-gateway/demo-token-p1-prev/',
      }),
      serverName: 'prod-gateway-01(10.0.10.21)',
      insertTime: now(-17890),
      updateTime: now(-17886),
    },
    // Project 2
    {
      id: 201,
      token: 'demo-token-p2-latest',
      projectId: 2,
      projectName: 'goploy-console',
      detail: '',
      state: 1,
      publisherId: 2,
      publisherName: 'Lin Wei',
      type: PublishTraceType.Pull,
      ext: JSON.stringify({
        branch: 'origin/main',
        commit: '3a1b29d6f40c8b21a5e7d0c94f82e3b1c7a69d02',
        message: 'fix(deploy): center dialogs and add fullscreen log viewer',
        author: 'Lin Wei',
        timestamp: Math.floor((Date.now() - 2000000) / 1000),
        diff: sampleDiff,
      }),
      serverName: '',
      insertTime: now(-1815),
      updateTime: now(-1812),
    },
    {
      id: 202,
      token: 'demo-token-p2-latest',
      projectId: 2,
      projectName: 'goploy-console',
      detail: '',
      state: 1,
      publisherId: 2,
      publisherName: 'Lin Wei',
      type: PublishTraceType.AfterPull,
      ext: JSON.stringify({ script: projects[1].script.afterPull.content }),
      serverName: '',
      insertTime: now(-1812),
      updateTime: now(-1805),
    },
    {
      id: 203,
      token: 'demo-token-p2-latest',
      projectId: 2,
      projectName: 'goploy-console',
      detail: '',
      state: 1,
      publisherId: 2,
      publisherName: 'Lin Wei',
      type: PublishTraceType.Deploy,
      ext: JSON.stringify({
        command: 'rsync -rtv dist/ root@10.0.10.21:/data/www/goploy-console/',
      }),
      serverName: 'prod-gateway-01(10.0.10.21)',
      insertTime: now(-1805),
      updateTime: now(-1800),
    },
    // Project 3
    {
      id: 301,
      token: 'demo-token-p3-latest',
      projectId: 3,
      projectName: 'order-service',
      detail: '',
      state: 1,
      publisherId: 2,
      publisherName: 'Lin Wei',
      type: PublishTraceType.Pull,
      ext: JSON.stringify({
        branch: 'origin/release/v2.4',
        commit: '9c4e18b2d7a3605f11e8c4b9a2d5e7f3018b6a44',
        message: 'feat(cart): add flash-sale inventory lock pre-check',
        author: 'Lin Wei',
        timestamp: Math.floor((Date.now() - 5600000) / 1000),
        diff: sampleDiff,
      }),
      serverName: '',
      insertTime: now(-5412),
      updateTime: now(-5409),
    },
    {
      id: 302,
      token: 'demo-token-p3-latest',
      projectId: 3,
      projectName: 'order-service',
      detail: '',
      state: 1,
      publisherId: 2,
      publisherName: 'Lin Wei',
      type: PublishTraceType.AfterPull,
      ext: JSON.stringify({ script: projects[2].script.afterPull.content }),
      serverName: '',
      insertTime: now(-5409),
      updateTime: now(-5404),
    },
    {
      id: 303,
      token: 'demo-token-p3-latest',
      projectId: 3,
      projectName: 'order-service',
      detail: '',
      state: 1,
      publisherId: 2,
      publisherName: 'Lin Wei',
      type: PublishTraceType.Deploy,
      ext: JSON.stringify({
        command: 'sftp upload -> deploy@10.0.20.11:/data/www/order-service',
      }),
      serverName: 'staging-app-01(10.0.20.11)',
      insertTime: now(-5404),
      updateTime: now(-5400),
    },
    // Project 4 - Failed build
    {
      id: 401,
      token: 'demo-token-p4-fail',
      projectId: 4,
      projectName: 'payment-worker',
      detail: '',
      state: 1,
      publisherId: 3,
      publisherName: 'Chen Xi',
      type: PublishTraceType.Pull,
      ext: JSON.stringify({
        branch: 'origin/develop',
        commit: '7f2a89c1e5b43d609a1c8e2f4b7d9a3e5c1f8b20',
        message: 'refactor(settlement): migrate webhook signature verification',
        author: 'Chen Xi',
        timestamp: Math.floor((Date.now() - 3300000) / 1000),
        diff: sampleDiff,
      }),
      serverName: '',
      insertTime: now(-3110),
      updateTime: now(-3107),
    },
    {
      id: 402,
      token: 'demo-token-p4-fail',
      projectId: 4,
      projectName: 'payment-worker',
      detail: sampleFailLog,
      state: 0,
      publisherId: 3,
      publisherName: 'Chen Xi',
      type: PublishTraceType.AfterPull,
      ext: JSON.stringify({ script: projects[3].script.afterPull.content }),
      serverName: '',
      insertTime: now(-3107),
      updateTime: now(-3100),
    },
    // Project 5
    {
      id: 501,
      token: 'demo-token-p5-latest',
      projectId: 5,
      projectName: 'analytics-pipeline',
      detail: '',
      state: 1,
      publisherId: 1,
      publisherName: 'Admin',
      type: PublishTraceType.Pull,
      ext: JSON.stringify({
        branch: 'origin/feat/clickhouse',
        commit: '5d8e41a9c3b27f60e1d4a8c5b9f2e6a1d3c7b809',
        message: 'perf(ingest): batch insert ClickHouse metrics every 500ms',
        author: 'Admin',
        timestamp: Math.floor((Date.now() - 9700000) / 1000),
        diff: sampleDiff,
      }),
      serverName: '',
      insertTime: now(-9610),
      updateTime: now(-9607),
    },
    {
      id: 502,
      token: 'demo-token-p5-latest',
      projectId: 5,
      projectName: 'analytics-pipeline',
      detail: '',
      state: 1,
      publisherId: 1,
      publisherName: 'Admin',
      type: PublishTraceType.AfterPull,
      ext: JSON.stringify({ script: projects[4].script.afterPull.content }),
      serverName: '',
      insertTime: now(-9607),
      updateTime: now(-9603),
    },
    {
      id: 503,
      token: 'demo-token-p5-latest',
      projectId: 5,
      projectName: 'analytics-pipeline',
      detail: '',
      state: 1,
      publisherId: 1,
      publisherName: 'Admin',
      type: PublishTraceType.Deploy,
      ext: JSON.stringify({
        command: 'rsync -rtv . deploy@10.0.30.15:/data/www/analytics-pipeline/',
      }),
      serverName: 'dev-sandbox-01(10.0.30.15)',
      insertTime: now(-9603),
      updateTime: now(-9600),
    },
  ]

  const projectFiles: ProjectFileData[] = [
    {
      id: 1,
      projectId: 1,
      filename: 'config/production.toml',
      insertTime: now(-86400 * 10),
      updateTime: now(-86400),
    },
    {
      id: 2,
      projectId: 2,
      filename: '.env.production',
      insertTime: now(-86400 * 8),
      updateTime: now(-86400 * 2),
    },
  ]

  const projectFileContents: Record<number, string> = {
    1: '[server]\nport = 8080\nread_timeout = "15s"\n\n[breaker]\nthreshold = 0.45\nmin_samples = 20\n',
    2: 'VITE_APP_BASE_API=/api\nVITE_APP_TITLE=Goploy Console\n',
  }

  const projectTasks: ProjectTaskData[] = [
    {
      id: 1,
      projectId: 1,
      branch: 'master',
      commit: '170b53f8a92c4e1b08d63f1e5a92c8d1b4e70a3c',
      date: now(86400),
      state: 1,
      isRun: 0,
      creator: 'Admin',
      creatorId: 1,
      editor: 'Admin',
      editorId: 1,
      insertTime: now(-3600),
      updateTime: now(-3600),
    },
  ]

  const projectProcesses: ProjectProcessData[] = [
    {
      id: 1,
      projectId: 1,
      name: 'goploy-gateway',
      status: 'systemctl status goploy-gateway --no-pager',
      start: 'systemctl start goploy-gateway',
      stop: 'systemctl stop goploy-gateway',
      restart: 'systemctl restart goploy-gateway',
      insertTime: now(-86400 * 10),
      updateTime: now(-86400 * 2),
    },
    {
      id: 2,
      projectId: 1,
      name: 'nginx-proxy',
      status: 'systemctl status nginx --no-pager',
      start: 'systemctl start nginx',
      stop: 'systemctl stop nginx',
      restart: 'nginx -t && systemctl reload nginx',
      insertTime: now(-86400 * 10),
      updateTime: now(-86400 * 2),
    },
    {
      id: 3,
      projectId: 2,
      name: 'nginx-console',
      status: 'systemctl status nginx --no-pager',
      start: 'systemctl start nginx',
      stop: 'systemctl stop nginx',
      restart: 'nginx -t && systemctl reload nginx',
      insertTime: now(-86400 * 9),
      updateTime: now(-86400 * 2),
    },
    {
      id: 4,
      projectId: 3,
      name: 'order-service',
      status: 'systemctl status order-service --no-pager',
      start: 'systemctl start order-service',
      stop: 'systemctl stop order-service',
      restart: 'systemctl restart order-service',
      insertTime: now(-86400 * 8),
      updateTime: now(-86400 * 1),
    },
    {
      id: 5,
      projectId: 3,
      name: 'order-consumer',
      status: 'systemctl status order-consumer --no-pager',
      start: 'systemctl start order-consumer',
      stop: 'systemctl stop order-consumer',
      restart: 'systemctl restart order-consumer',
      insertTime: now(-86400 * 8),
      updateTime: now(-86400 * 1),
    },
    {
      id: 6,
      projectId: 4,
      name: 'payment-worker',
      status: 'systemctl status payment-worker --no-pager',
      start: 'systemctl start payment-worker',
      stop: 'systemctl stop payment-worker',
      restart: 'systemctl restart payment-worker',
      insertTime: now(-86400 * 7),
      updateTime: now(-86400 * 1),
    },
    {
      id: 7,
      projectId: 5,
      name: 'celery-worker',
      status: 'supervisorctl status analytics-worker',
      start: 'supervisorctl start analytics-worker',
      stop: 'supervisorctl stop analytics-worker',
      restart: 'supervisorctl restart analytics-worker',
      insertTime: now(-86400 * 6),
      updateTime: now(-86400 * 1),
    },
    {
      id: 8,
      projectId: 6,
      name: 'docs-nginx',
      status: 'systemctl status nginx --no-pager',
      start: 'systemctl start nginx',
      stop: 'systemctl stop nginx',
      restart: 'nginx -t && systemctl reload nginx',
      insertTime: now(-86400 * 5),
      updateTime: now(-86400 * 1),
    },
  ]

  const monitors: MonitorData[] = [
    {
      id: 1,
      namespaceId: 1,
      name: 'Gateway Healthz',
      type: 1,
      target: {
        items: ['https://api.goploy.cn/healthz'],
        timeout: 5,
      },
      second: 30,
      times: 3,
      silentCycle: 10,
      notifyType: 2,
      notifyTarget: 'https://oapi.dingtalk.com/robot/send?access_token=demo',
      description: 'Primary production API gateway HTTP probe',
      errorContent: '',
      successServerId: 0,
      successScript: '',
      failServerId: 0,
      failScript: '',
      state: 1,
      insertTime: now(-86400 * 30),
      updateTime: now(-600),
    },
    {
      id: 2,
      namespaceId: 1,
      name: 'MySQL Primary TCP',
      type: 2,
      target: {
        items: ['10.0.10.21:3306'],
        timeout: 3,
      },
      second: 60,
      times: 2,
      silentCycle: 15,
      notifyType: 3,
      notifyTarget: 'https://open.feishu.cn/open-apis/bot/v2/hook/demo',
      description: 'Database port reachability check',
      errorContent: '',
      successServerId: 0,
      successScript: '',
      failServerId: 0,
      failScript: '',
      state: 1,
      insertTime: now(-86400 * 25),
      updateTime: now(-1200),
    },
    {
      id: 3,
      namespaceId: 1,
      name: 'Nginx Master Process',
      type: 4,
      target: {
        items: [1],
        timeout: 5,
        process: 'nginx',
      },
      second: 60,
      times: 1,
      silentCycle: 5,
      notifyType: 1,
      notifyTarget: 'https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=demo',
      description: 'Ensure nginx master process stays alive on gateway',
      errorContent: '',
      successServerId: 0,
      successScript: '',
      failServerId: 1,
      failScript: 'systemctl reload nginx',
      state: 1,
      insertTime: now(-86400 * 20),
      updateTime: now(-2400),
    },
  ]

  const serverMonitors: ServerMonitorData[] = [
    {
      id: 1,
      serverId: 1,
      item: 'cpu',
      formula: 'avg',
      operator: '>=',
      value: '85',
      groupCycle: 5,
      lastCycle: 3,
      silentCycle: 30,
      startTime: '00:00',
      endTime: '23:59',
      notifyType: 2,
      notifyTarget: 'https://oapi.dingtalk.com/robot/send?access_token=demo',
      insertTime: now(-86400 * 14),
      updateTime: now(-86400 * 2),
    },
    {
      id: 2,
      serverId: 1,
      item: 'ram',
      formula: 'avg',
      operator: '>=',
      value: '90',
      groupCycle: 5,
      lastCycle: 3,
      silentCycle: 30,
      startTime: '00:00',
      endTime: '23:59',
      notifyType: 3,
      notifyTarget: 'https://open.feishu.cn/open-apis/bot/v2/hook/demo',
      insertTime: now(-86400 * 14),
      updateTime: now(-86400 * 2),
    },
  ]

  const serverProcesses: ServerProcessData[] = [
    {
      id: 1,
      name: 'Nginx Service',
      items: [
        { name: 'status', command: 'systemctl status nginx --no-pager' },
        { name: 'reload', command: 'nginx -t && systemctl reload nginx' },
        { name: 'restart', command: 'systemctl restart nginx' },
      ],
      InsertTime: now(-86400 * 15),
      UpdateTime: now(-86400 * 2),
    },
    {
      id: 2,
      name: 'Goploy Agent',
      items: [
        { name: 'status', command: 'systemctl status goploy-agent' },
        { name: 'restart', command: 'systemctl restart goploy-agent' },
      ],
      InsertTime: now(-86400 * 10),
      UpdateTime: now(-86400),
    },
  ]

  const crons: CronData[] = [
    {
      id: 1,
      serverId: 1,
      expression: '0 3 * * *',
      command: '/usr/local/bin/backup-mysql.sh --retain 7',
      singleMode: 1,
      logLevel: 1,
      description: 'Nightly MySQL snapshot backup',
      creator: 'Admin',
      creatorId: 1,
      editor: 'Admin',
      editorId: 1,
      state: 1,
      InsertTime: now(-86400 * 20),
      UpdateTime: now(-86400 * 2),
    },
    {
      id: 2,
      serverId: 1,
      expression: '*/15 * * * *',
      command: '/usr/bin/find /var/log/nginx -name "*.gz" -mtime +14 -delete',
      singleMode: 0,
      logLevel: 2,
      description: 'Clean rotated nginx archives older than 14 days',
      creator: 'Lin Wei',
      creatorId: 2,
      editor: 'Lin Wei',
      editorId: 2,
      state: 1,
      InsertTime: now(-86400 * 12),
      UpdateTime: now(-86400),
    },
    {
      id: 3,
      serverId: 3,
      expression: '30 2 * * 0',
      command: 'docker system prune -af --filter "until=168h"',
      singleMode: 1,
      logLevel: 1,
      description: 'Weekly Docker image cache cleanup on staging',
      creator: 'Chen Xi',
      creatorId: 3,
      editor: 'Chen Xi',
      editorId: 3,
      state: 1,
      InsertTime: now(-86400 * 8),
      UpdateTime: now(-86400),
    },
  ]

  const cronLogs: CronLogData[] = [
    {
      id: 1,
      serverId: 1,
      cronId: 1,
      execCode: 0,
      message:
        'mysqldump completed: /data/backups/goploy_20261218.sql.gz (42.8 MB)',
      ReportTime: now(-21600),
      InsertTime: now(-21600),
    },
    {
      id: 2,
      serverId: 1,
      cronId: 1,
      execCode: 0,
      message:
        'mysqldump completed: /data/backups/goploy_20261217.sql.gz (41.9 MB)',
      ReportTime: now(-108000),
      InsertTime: now(-108000),
    },
  ]

  const templates: TemplateData[] = [
    {
      id: 1,
      name: 'Disk & Memory Snapshot',
      content: 'df -h\nfree -h\nuptime\n',
      description: 'Quick resource health snapshot across servers',
      insertTime: now(-86400 * 10),
      updateTime: now(-86400 * 10),
    },
    {
      id: 2,
      name: 'Nginx Config Test & Reload',
      content: 'nginx -t && systemctl reload nginx\n',
      description: 'Validate nginx syntax before zero-downtime reload',
      insertTime: now(-86400 * 8),
      updateTime: now(-86400 * 8),
    },
  ]

  const notifications: NotificationData[] = [
    {
      id: 1,
      useBy: 'deploy',
      type: 2,
      title: 'Deploy Notice (DingTalk)',
      template:
        '#### Goploy Deploy Notice\n- Project: **${PROJECT_NAME}**\n- Branch: `${BRANCH}`\n- Commit: `${COMMIT_SHORT_ID}`\n- Publisher: ${PUBLISHER_NAME}\n- Status: ${DEPLOY_STATE}',
      insertTime: now(-86400 * 60),
      updateTime: now(-86400 * 5),
    },
    {
      id: 2,
      useBy: 'monitor',
      type: 3,
      title: 'Monitor Alert (Feishu)',
      template:
        'Monitor **${MONITOR_NAME}** alert triggered:\n${ERROR_CONTENT}\nTime: ${TIME}',
      insertTime: now(-86400 * 60),
      updateTime: now(-86400 * 5),
    },
  ]

  const nginxConfigs: Record<string, string> = {
    'goploy.conf': [
      'upstream goploy_backend {',
      '    server 10.0.10.21:8080 weight=5 max_fails=3 fail_timeout=15s;',
      '    server 10.0.10.22:8080 weight=5 max_fails=3 fail_timeout=15s;',
      '    keepalive 64;',
      '}',
      '',
      'server {',
      '    listen 443 ssl http2;',
      '    server_name goploy.cn;',
      '',
      '    ssl_certificate     /etc/nginx/ssl/goploy.cn.pem;',
      '    ssl_certificate_key /etc/nginx/ssl/goploy.cn.key;',
      '',
      '    location / {',
      '        proxy_pass http://goploy_backend;',
      '        proxy_set_header Host $host;',
      '        proxy_set_header X-Real-IP $remote_addr;',
      '        proxy_set_header Upgrade $http_upgrade;',
      '        proxy_set_header Connection "upgrade";',
      '    }',
      '}',
      '',
    ].join('\n'),
    'console.conf': [
      'server {',
      '    listen 80;',
      '    server_name console.goploy.cn;',
      '    root /data/www/goploy-console;',
      '    index index.html;',
      '',
      '    gzip_static on;',
      '    location / {',
      '        try_files $uri $uri/ /index.html;',
      '    }',
      '}',
      '',
    ].join('\n'),
  }

  const loginLogs: LoginLogData[] = [
    {
      id: 1,
      account: 'admin',
      remoteAddr: '116.228.89.14',
      userAgent:
        'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 Chrome/131.0',
      referer: 'https://zhenorzz.github.io/goploy/',
      reason: '',
      loginTime: now(-120),
    },
    {
      id: 2,
      account: 'linwei',
      remoteAddr: '101.88.142.33',
      userAgent:
        'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0',
      referer: 'https://zhenorzz.github.io/goploy/',
      reason: '',
      loginTime: now(-7200),
    },
    {
      id: 3,
      account: 'chenxi',
      remoteAddr: '183.192.41.88',
      userAgent:
        'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/130.0',
      referer: 'https://zhenorzz.github.io/goploy/',
      reason: '',
      loginTime: now(-18000),
    },
  ]

  const operationLogs: OperationLogData[] = [
    {
      id: 1,
      namespaceId: 1,
      userId: 1,
      router: '/deploy/index',
      api: '/deploy/publish',
      requestTime: now(-435),
      requestData: JSON.stringify({
        projectId: 1,
        branch: 'master',
        customVariables: [{ name: 'DEPLOY_MODE', value: 'rolling' }],
      }),
      responseTime: now(-434),
      responseData: JSON.stringify({ code: 0, message: 'ok' }),
    },
    {
      id: 2,
      namespaceId: 1,
      userId: 2,
      router: '/project/index',
      api: '/project/edit',
      requestTime: now(-2100),
      requestData: JSON.stringify({ id: 2, name: 'goploy-console' }),
      responseTime: now(-2099),
      responseData: JSON.stringify({ code: 0, message: 'ok' }),
    },
  ]

  const sftpLogs: SftpLogData[] = [
    {
      id: 1,
      namespaceId: 1,
      userId: 1,
      username: 'Admin',
      serverId: 1,
      serverName: 'prod-gateway-01',
      remoteAddr: '116.228.89.14',
      userAgent: 'Chrome/131.0',
      type: 'edit',
      path: '/etc/nginx/conf.d/goploy.conf',
      reason: '',
    },
    {
      id: 2,
      namespaceId: 1,
      userId: 2,
      username: 'Lin Wei',
      serverId: 1,
      serverName: 'prod-gateway-01',
      remoteAddr: '101.88.142.33',
      userAgent: 'Chrome/131.0',
      type: 'upload',
      path: '/data/www/goploy/config/routes.yaml',
      reason: '',
    },
  ]

  const terminalLogs: TerminalLogData[] = [
    {
      id: 1,
      namespaceId: 1,
      userId: 1,
      username: 'Admin',
      serverId: 1,
      serverName: 'prod-gateway-01',
      remoteAddr: '116.228.89.14',
      userAgent: 'Chrome/131.0',
      startTime: now(-3600),
      endTime: now(-3480),
    },
    {
      id: 2,
      namespaceId: 1,
      userId: 2,
      username: 'Lin Wei',
      serverId: 3,
      serverName: 'staging-app-01',
      remoteAddr: '101.88.142.33',
      userAgent: 'Chrome/131.0',
      startTime: now(-10800),
      endTime: now(-10500),
    },
  ]

  const commitsByProject: Record<number, CommitData[]> = {
    1: [
      {
        branch: 'master',
        commit: '170b53f8a92c4e1b08d63f1e5a92c8d1b4e70a3c',
        author: 'Admin',
        timestamp: Math.floor((Date.now() - 480000) / 1000),
        message: 'feat(gateway): add adaptive circuit breaker metrics',
        tag: 'v1.19.1',
        diff: sampleDiff,
      },
      {
        branch: 'master',
        commit: '8c2e91d4a7b53f0192e6c8d3a1f4b7e90c2a5d11',
        author: 'Lin Wei',
        timestamp: Math.floor((Date.now() - 18000000) / 1000),
        message: 'perf(proxy): reuse upstream HTTP/2 connection pool',
        tag: 'v1.19.0',
        diff: sampleDiff,
      },
      {
        branch: 'master',
        commit: '4a9f02e6c1d8b3750a2e9c4f1d6b8e3a7c5f0d22',
        author: 'Chen Xi',
        timestamp: Math.floor((Date.now() - 86400000) / 1000),
        message: 'fix(tls): support OCSP stapling cache refresh',
        tag: '',
        diff: sampleDiff,
      },
    ],
  }

  const fsRoot: VirtualFsNode = {
    isDir: true,
    mode: 'drwxr-xr-x',
    modTime: now(-86400 * 30),
    children: {
      data: {
        isDir: true,
        mode: 'drwxr-xr-x',
        modTime: now(-3600),
        children: {
          www: {
            isDir: true,
            mode: 'drwxr-xr-x',
            modTime: now(-1800),
            children: {
              goploy: {
                isDir: true,
                mode: 'drwxr-xr-x',
                modTime: now(-420),
                children: {
                  'goploy.toml': {
                    isDir: false,
                    mode: '-rw-r--r--',
                    modTime: now(-420),
                    content: [
                      'env = "production"',
                      '',
                      '[app]',
                      'deployLimit = 50',
                      'repositoryPath = "/var/lib/goploy/repository"',
                      '',
                      '[web]',
                      'port = "80"',
                      '',
                      '[db]',
                      'type = "mysql"',
                      'host = "10.0.10.21"',
                      'port = "3306"',
                      'database = "goploy"',
                      '',
                    ].join('\n'),
                  },
                  'deploy.sh': {
                    isDir: false,
                    mode: '-rwxr-xr-x',
                    modTime: now(-3600),
                    content:
                      '#!/usr/bin/env bash\nset -euo pipefail\necho "Deploying goploy v1.19.1..."\nsystemctl reload-or-restart goploy\n',
                  },
                  'README.md': {
                    isDir: false,
                    mode: '-rw-r--r--',
                    modTime: now(-86400),
                    content:
                      '# Goploy Demo Workspace\n\nDouble-click any text file in SFTP to edit it with the built-in offline CodeEditor, or drag & drop local files to simulate upload.\n',
                  },
                  '.env': {
                    isDir: false,
                    mode: '-rw-------',
                    modTime: now(-86400 * 2),
                    content: 'GOPLOY_ENV=production\nGOPLOY_LOG_LEVEL=info\n',
                  },
                  config: {
                    isDir: true,
                    mode: 'drwxr-xr-x',
                    modTime: now(-7200),
                    children: {
                      'routes.yaml': {
                        isDir: false,
                        mode: '-rw-r--r--',
                        modTime: now(-7200),
                        content:
                          'routes:\n  - path: /api/v1/orders\n    upstream: order-service\n    timeout: 5s\n  - path: /api/v1/payments\n    upstream: payment-worker\n    timeout: 10s\n',
                      },
                    },
                  },
                },
              },
            },
          },
        },
      },
      etc: {
        isDir: true,
        mode: 'drwxr-xr-x',
        modTime: now(-86400 * 5),
        children: {
          nginx: {
            isDir: true,
            mode: 'drwxr-xr-x',
            modTime: now(-7200),
            children: {
              'nginx.conf': {
                isDir: false,
                mode: '-rw-r--r--',
                modTime: now(-86400 * 5),
                content:
                  'user www-data;\nworker_processes auto;\nevents { worker_connections 4096; }\nhttp {\n    include /etc/nginx/conf.d/*.conf;\n}\n',
              },
              'conf.d': {
                isDir: true,
                mode: 'drwxr-xr-x',
                modTime: now(-3600),
                children: {
                  'goploy.conf': {
                    isDir: false,
                    mode: '-rw-r--r--',
                    modTime: now(-3600),
                    content: nginxConfigs['goploy.conf'],
                  },
                  'console.conf': {
                    isDir: false,
                    mode: '-rw-r--r--',
                    modTime: now(-7200),
                    content: nginxConfigs['console.conf'],
                  },
                },
              },
            },
          },
        },
      },
      var: {
        isDir: true,
        mode: 'drwxr-xr-x',
        modTime: now(-3600),
        children: {
          log: {
            isDir: true,
            mode: 'drwxr-xr-x',
            modTime: now(-120),
            children: {
              'goploy.log': {
                isDir: false,
                mode: '-rw-r--r--',
                modTime: now(-120),
                content: [
                  '2026-12-18 20:51:10 INFO  [deploy] start project=goploy-gateway branch=master',
                  '2026-12-18 20:51:12 INFO  [git] checked out 170b53f8a92c4e1b',
                  '2026-12-18 20:51:16 INFO  [rsync] synced 2 servers in 1.8s',
                  '2026-12-18 20:51:17 INFO  [deploy] finished project=goploy-gateway state=success',
                ].join('\n'),
              },
            },
          },
        },
      },
    },
  }

  return {
    nextId: 1000,
    apiKey: 'gp_demo_9f8a2c4b1e7d603f5a9c8e1b4d7f2a6c',
    namespaces,
    users,
    roles,
    permissions,
    rolePermissions,
    namespaceUsers,
    servers,
    projects,
    publishTraces,
    traceDetails,
    projectFiles,
    projectFileContents,
    projectTasks,
    projectProcesses,
    monitors,
    serverMonitors,
    serverProcesses,
    crons,
    cronLogs,
    templates,
    notifications,
    nginxConfigs,
    loginLogs,
    operationLogs,
    sftpLogs,
    terminalLogs,
    commitsByProject,
    fsRoot,
  }
}

export type DemoState = ReturnType<typeof createInitialDemoState>

export const demoState: DemoState = createInitialDemoState()

export function getPublishLogs(): PublishLogData[] {
  const seen = new Set<string>()
  const list: PublishLogData[] = []
  for (const trace of demoState.publishTraces) {
    if (seen.has(trace.token)) continue
    seen.add(trace.token)
    const tokenTraces = demoState.publishTraces.filter(
      (t) => t.token === trace.token
    )
    const failed = tokenTraces.some((t) => t.state === 0)
    list.push({
      token: trace.token,
      publisherId: trace.publisherId,
      publisherName: trace.publisherName,
      projectId: trace.projectId,
      projectName: trace.projectName,
      state: failed ? 0 : 1,
      insertTime: trace.insertTime,
    })
  }
  return list
}

export function resolveFsNode(dirPath: string): VirtualFsNode | null {
  const parts = dirPath.split('/').filter(Boolean)
  let current: VirtualFsNode | undefined = demoState.fsRoot
  for (const part of parts) {
    if (!current || !current.isDir || !current.children) return null
    current = current.children[part]
  }
  return current ?? null
}

export function listFsDir(dirPath: string): ServerSFTPFile[] | null {
  const node = resolveFsNode(dirPath)
  if (!node || !node.isDir || !node.children) return null
  return Object.entries(node.children).map(([name, child], idx) => ({
    uuid: idx + 1,
    name,
    isDir: child.isDir,
    mode: child.mode,
    modTime: child.modTime,
    size: child.isDir ? 4096 : child.content?.length ?? 0,
    icon: child.isDir ? 'file-dir' : '',
    uploading: false,
  }))
}

export function listNginxFiles(): ServerNginxData[] {
  return Object.entries(demoState.nginxConfigs).map(([name, content]) => ({
    name,
    dir: '/etc/nginx/conf.d',
    mode: '-rw-r--r--',
    modTime: formatNow(-3600),
    size: content.length,
  }))
}

export function buildDemoAsciinemaCast(): string {
  const header = JSON.stringify({
    version: 2,
    width: 96,
    height: 24,
    timestamp: Math.floor(Date.now() / 1000) - 3600,
    title: 'prod-gateway-01 (Goploy Demo Recording)',
  })
  const frames: [number, string, string][] = [
    [0.1, 'o', '\x1b[32mroot@prod-gateway-01\x1b[0m:\x1b[34m~\x1b[0m# '],
    [0.6, 'o', 'uptime\r\n'],
    [
      0.8,
      'o',
      ' 20:50:12 up 48 days, 11:24,  1 user,  load average: 0.28, 0.34, 0.31\r\n',
    ],
    [1.1, 'o', '\x1b[32mroot@prod-gateway-01\x1b[0m:\x1b[34m~\x1b[0m# '],
    [1.8, 'o', 'systemctl status goploy-gateway --no-pager\r\n'],
    [
      2.1,
      'o',
      '\x1b[32m●\x1b[0m goploy-gateway.service - Goploy API Gateway\r\n',
    ],
    [
      2.3,
      'o',
      '     Loaded: loaded (/etc/systemd/system/goploy-gateway.service; enabled)\r\n',
    ],
    [
      2.5,
      'o',
      '     Active: \x1b[32mactive (running)\x1b[0m since Fri 2026-12-18 20:51:16 CST\r\n',
    ],
    [3.0, 'o', '\x1b[32mroot@prod-gateway-01\x1b[0m:\x1b[34m~\x1b[0m# '],
  ]
  return [header, ...frames.map((f) => JSON.stringify(f))].join('\n') + '\n'
}
