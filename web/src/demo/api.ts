import type {
  AxiosAdapter,
  AxiosResponse,
  InternalAxiosRequestConfig,
} from 'axios'
import { DeployState, PublishTraceType } from '@/api/deploy'
import {
  ALL_PERMISSION_IDS,
  buildDemoAsciinemaCast,
  demoState,
  formatNow,
  getPublishLogs,
  listNginxFiles,
  resolveFsNode,
} from './data'
import { runSimulatedDeploy } from './ws'

function ok<T>(
  config: InternalAxiosRequestConfig,
  data: T
): AxiosResponse<{ code: number; message: string; data: T }> {
  return {
    data: { code: 0, message: '', data },
    status: 200,
    statusText: 'OK',
    headers: { 'content-type': 'application/json' },
    config,
  }
}

function parseBody(config: InternalAxiosRequestConfig): Record<string, any> {
  const params =
    config.params && typeof config.params === 'object' ? config.params : {}
  let body: Record<string, any> = {}
  if (typeof config.data === 'string' && config.data.trim()) {
    try {
      body = JSON.parse(config.data)
    } catch {
      body = {}
    }
  } else if (config.data && typeof config.data === 'object') {
    body = config.data
  }
  return { ...params, ...body }
}

function normalizePath(url?: string): string {
  if (!url) return ''
  const base = import.meta.env.VITE_APP_BASE_API || ''
  let path = url.split('?')[0]
  if (base && path.startsWith(base)) {
    path = path.slice(base.length)
  }
  return path.startsWith('/') ? path : `/${path}`
}

function generateReportSeries(
  type: number,
  datetimeRange: string
): Record<string, { reportTime: string; value: string }[]> {
  const parts = (datetimeRange || '').split(',')
  const end = parts[1] ? new Date(parts[1]).getTime() : Date.now()
  const start = parts[0] ? new Date(parts[0]).getTime() : end - 3600 * 1000
  const points = 24
  const step = Math.max(1000, Math.floor((end - start) / points))

  const makePoints = (base: number, amp: number, decimals = 1) =>
    Array.from({ length: points + 1 }, (_, i) => {
      const ts = start + i * step
      const wave = Math.sin(i * 0.55) * amp + Math.cos(i * 0.27) * (amp * 0.45)
      const val = Math.max(0, base + wave)
      return {
        reportTime: new Date(ts).toISOString(),
        value: val.toFixed(decimals),
      }
    })

  switch (type) {
    case 1:
      return { cpu: makePoints(26, 9) }
    case 2:
      return { ram: makePoints(54, 4) }
    case 3:
      return {
        load1: makePoints(0.45, 0.18, 2),
        load5: makePoints(0.42, 0.12, 2),
        load15: makePoints(0.38, 0.08, 2),
      }
    case 4:
      return {
        established: makePoints(142, 24, 0),
        time_wait: makePoints(28, 10, 0),
      }
    case 5:
      return {
        eth0_rx: makePoints(420000, 120000, 0),
        eth0_tx: makePoints(680000, 180000, 0),
      }
    case 6:
      return {
        lo_rx: makePoints(95000, 22000, 0),
        lo_tx: makePoints(95000, 22000, 0),
      }
    case 7:
      return {
        '/': makePoints(34, 0.4),
        '/data': makePoints(29, 0.6),
      }
    case 8:
      return {
        read_iops: makePoints(65, 18, 0),
        write_iops: makePoints(112, 30, 0),
      }
    default:
      return {}
  }
}

function paginate<T>(list: T[], page = 1, rows = 20): T[] {
  const p = Math.max(1, Number(page) || 1)
  const r = Math.max(1, Number(rows) || 20)
  return list.slice((p - 1) * r, p * r)
}

function splitPath(fullPath: string): { parentDir: string; name: string } {
  const clean = fullPath.replace(/\/+$/, '') || '/'
  const idx = clean.lastIndexOf('/')
  if (idx <= 0) return { parentDir: '/', name: clean.slice(1) }
  return { parentDir: clean.slice(0, idx), name: clean.slice(idx + 1) }
}

function handleDemoRoute(path: string, payload: Record<string, any>): unknown {
  const now = formatNow()

  switch (path) {
    // ===== Auth & User =====
    case '/user/getConfig':
      return {
        ldap: { enabled: false },
        captcha: { enabled: false },
        mediaURL: { dingtalk: '', feishu: '' },
      }
    case '/user/login':
    case '/user/extLogin':
    case '/user/mediaLogin':
      return {
        namespaceList: demoState.namespaces.map((n) => ({
          id: n.id,
          name: n.name,
          roleId: 0,
        })),
      }
    case '/user/info':
      return {
        userInfo: {
          id: 1,
          account: 'admin',
          name: 'Admin',
          superManager: 1,
        },
        namespace: {
          id: 1,
          permissionIds: ALL_PERMISSION_IDS,
        },
      }
    case '/user/getList':
      return { list: [...demoState.users] }
    case '/user/add': {
      const id = ++demoState.nextId
      demoState.users.push({
        id,
        account: payload.account,
        name: payload.name,
        contact: payload.contact || '',
        password: '',
        state: 1,
        superManager: Number(payload.superManager) || 0,
        lastLoginTime: '',
        insertTime: now,
        updateTime: now,
      })
      return { id }
    }
    case '/user/edit': {
      const u = demoState.users.find((item) => item.id === Number(payload.id))
      if (u) {
        u.name = payload.name ?? u.name
        u.contact = payload.contact ?? u.contact
        u.superManager = Number(payload.superManager ?? u.superManager)
        u.updateTime = now
      }
      return {}
    }
    case '/user/remove': {
      const idx = demoState.users.findIndex(
        (item) => item.id === Number(payload.id)
      )
      if (idx >= 0 && demoState.users[idx].id !== 1) {
        demoState.users.splice(idx, 1)
      }
      return {}
    }
    case '/user/getApiKey':
      return demoState.apiKey
    case '/user/generateApiKey':
      demoState.apiKey =
        'gp_demo_' +
        Math.random().toString(16).slice(2) +
        Math.random().toString(16).slice(2)
      return demoState.apiKey
    case '/user/changePassword':
      return {}

    // ===== Deploy =====
    case '/deploy/getList':
      return { list: demoState.projects.map((p) => ({ ...p })) }
    case '/deploy/getPreview': {
      const projectId = Number(payload.projectId)
      const pullList = demoState.publishTraces.filter(
        (t) => t.projectId === projectId && t.type === PublishTraceType.Pull
      )
      const filtered = pullList.filter((item) => {
        if (payload.branch && !item.ext.includes(String(payload.branch))) {
          return false
        }
        if (payload.commit && !item.ext.includes(String(payload.commit))) {
          return false
        }
        if (payload.token && !item.token.includes(String(payload.token))) {
          return false
        }
        if (payload.userId && item.publisherId !== Number(payload.userId)) {
          return false
        }
        return true
      })
      const page = Number(payload.page) || 1
      const rows = Number(payload.rows) || 10
      const list = paginate(filtered, page, rows).map((pull) => {
        const group = demoState.publishTraces.filter(
          (t) => t.token === pull.token
        )
        const hasFail = group.some((t) => t.state === 0)
        return {
          ...pull,
          state: hasFail ? 0 : 1,
        }
      })
      return {
        list,
        pagination: { page, rows, total: filtered.length },
      }
    }
    case '/deploy/getPublishTrace': {
      const token = String(payload.lastPublishToken || '')
      return {
        list: demoState.publishTraces
          .filter((t) => t.token === token)
          .map((t) => ({ ...t })),
      }
    }
    case '/deploy/getPublishTraceDetail': {
      const id = Number(payload.id)
      const trace = demoState.publishTraces.find((t) => t.id === id)
      return {
        detail:
          demoState.traceDetails[id] ||
          trace?.detail ||
          '[demo] Command completed with exit code 0.',
      }
    }
    case '/deploy/publish':
    case '/deploy/greyPublish': {
      const token = runSimulatedDeploy(Number(payload.projectId), {
        branch: payload.branch,
        commit: payload.commit,
      })
      return { token }
    }
    case '/deploy/rebuild': {
      const token = runSimulatedDeploy(Number(payload.projectId))
      return { type: 'publish', token }
    }
    case '/deploy/resetState': {
      const p = demoState.projects.find(
        (item) => item.id === Number(payload.projectId)
      )
      if (p) {
        p.deployState = DeployState.Uninitialized
        p.updateTime = now
      }
      return {}
    }
    case '/deploy/review':
      return {}
    case '/deploy/fileCompare': {
      const project = demoState.projects.find(
        (p) => p.id === Number(payload.projectId)
      )
      const serverIds = project?.serverIds || [1]
      return serverIds.map((sid, idx) => {
        const srv =
          demoState.servers.find((s) => s.id === sid) ?? demoState.servers[0]
        return {
          serverId: srv.id,
          serverName: srv.name,
          isModified: idx === 0,
          remoteSize: 1248,
          localSize: idx === 0 ? 1312 : 1248,
        }
      })
    }
    case '/deploy/fileDiff':
      return {
        srcText:
          'server:\n  port: 8080\n  timeout: 15s\n  breaker_threshold: 0.45\n',
        distText:
          'server:\n  port: 8080\n  timeout: 30s\n  breaker_threshold: 0.50\n',
      }
    case '/deploy/manageProcess': {
      const proc = demoState.projectProcesses.find(
        (p) => p.id === Number(payload.projectProcessId)
      )
      const serviceName = proc?.name || 'goploy-service'
      const cmd = String(payload.command || 'status')
      const stdoutByCmd: Record<string, string> = {
        status: [
          `● ${serviceName}.service - ${serviceName} service`,
          `     Loaded: loaded (/etc/systemd/system/${serviceName}.service; enabled; preset: enabled)`,
          `     Active: active (running) since Mon 2026-12-21 09:12:44 CST; 1 day 2h ago`,
          `   Main PID: 18426 (${serviceName})`,
          `      Tasks: 14 (limit: 4915)`,
          `     Memory: 68.4M`,
          `        CPU: 14.821s`,
          `     CGroup: /system.slice/${serviceName}.service`,
          `             └─18426 /data/www/${serviceName}/bin/${serviceName} --env=prod`,
          ``,
          `Dec 22 11:42:10 prod-node-01 ${serviceName}[18426]: level=info msg="health check ok" latency=1.8ms`,
          `Dec 22 11:46:10 prod-node-01 ${serviceName}[18426]: level=info msg="worker pool healthy" active=4 idle=12`,
        ].join('\n'),
        start: `Started ${serviceName}.service - ${serviceName} service.\nActive: active (running) [PID 19204]`,
        restart: `Stopping ${serviceName}.service...\nStopped ${serviceName}.service.\nStarted ${serviceName}.service - ${serviceName} service.\nActive: active (running) [PID 19248]`,
        stop: `Stopping ${serviceName}.service...\nStopped ${serviceName}.service.\nActive: inactive (dead)`,
      }
      return {
        execRes: true,
        stdout:
          stdoutByCmd[cmd] ||
          `[demo] Executed '${cmd}' on ${serviceName} successfully.`,
        stderr: '',
        startTime: now,
        endTime: formatNow(1),
      }
    }

    // ===== Project =====
    case '/project/getList':
      return { list: demoState.projects.map((p) => ({ ...p })) }
    case '/project/getLabelList': {
      const labels = new Set<string>()
      for (const p of demoState.projects) {
        for (const l of (p.label || '').split(',')) {
          if (l.trim()) labels.add(l.trim())
        }
      }
      return { list: Array.from(labels) }
    }
    case '/project/pingRepos':
    case '/project/getRemoteBranchList':
      return { branch: ['master', 'main', 'develop', 'release/v2.4'] }
    case '/project/add': {
      const id = ++demoState.nextId
      demoState.projects.unshift({
        id,
        namespaceId: 1,
        userId: 1,
        name: payload.name || `demo-project-${id}`,
        repoType: payload.repoType || 'git',
        url: payload.url || 'https://github.com/zhenorzz/goploy.git',
        path: payload.path || `/data/www/${payload.name || 'demo'}`,
        environment: Number(payload.environment) || 1,
        branch: payload.branch || 'master',
        label: payload.label || '',
        symlinkPath: payload.symlinkPath || '',
        symlinkBackupNumber: Number(payload.symlinkBackupNumber) || 0,
        review: Number(payload.review) || 0,
        reviewURL: payload.reviewURL || '',
        script: payload.script || {
          afterPull: { mode: '', content: '' },
          afterDeploy: { mode: '', content: '' },
          deployFinish: { mode: '', content: '' },
          customVariables: [],
        },
        transferType: payload.transferType || 'rsync',
        transferOption: payload.transferOption || '-rtv --exclude .git',
        deployServerMode: payload.deployServerMode || 'serial',
        autoDeploy: 0,
        publisherId: 0,
        publisherName: '',
        publishExt: '',
        deployState: DeployState.Uninitialized,
        lastPublishToken: '',
        notifyType: Number(payload.notifyType) || 0,
        notifyTarget: payload.notifyTarget || '',
        serverIds: Array.isArray(payload.serverIds) ? payload.serverIds : [1],
        userIds: Array.isArray(payload.userIds) ? payload.userIds : [1],
        state: 1,
        insertTime: now,
        updateTime: now,
      })
      return { id }
    }
    case '/project/edit': {
      const p = demoState.projects.find(
        (item) => item.id === Number(payload.id)
      )
      if (p) {
        Object.assign(p, payload, { updateTime: now })
      }
      return {}
    }
    case '/project/remove': {
      const idx = demoState.projects.findIndex(
        (item) => item.id === Number(payload.id)
      )
      if (idx >= 0) demoState.projects.splice(idx, 1)
      return {}
    }
    case '/project/setAutoDeploy': {
      const p = demoState.projects.find(
        (item) => item.id === Number(payload.id)
      )
      if (p) p.autoDeploy = Number(payload.autoDeploy)
      return {}
    }
    case '/project/getBindServerList': {
      const p = demoState.projects.find(
        (item) => item.id === Number(payload.id)
      )
      if (!p) return { list: [] }
      return {
        list: p.serverIds
          .map((sid, idx) => {
            const server = demoState.servers.find((s) => s.id === sid)
            if (!server) return null
            return {
              id: p.id * 100 + idx,
              projectId: p.id,
              serverId: server.id,
              project: p,
              server,
              insertTime: p.insertTime,
              updateTime: p.updateTime,
            }
          })
          .filter(Boolean),
      }
    }
    case '/project/getBindUserList': {
      const p = demoState.projects.find(
        (item) => item.id === Number(payload.id)
      )
      if (!p) return { list: [] }
      return {
        list: p.userIds
          .map((uid, idx) => {
            const user = demoState.users.find((u) => u.id === uid)
            if (!user) return null
            return {
              id: p.id * 100 + idx,
              projectId: p.id,
              userId: user.id,
              project: p,
              user,
              role: user.superManager ? 'manager' : 'developer',
              insertTime: p.insertTime,
              updateTime: p.updateTime,
            }
          })
          .filter(Boolean),
      }
    }
    case '/project/getProjectFileList':
      return {
        list: demoState.projectFiles.filter(
          (f) => f.projectId === Number(payload.id)
        ),
      }
    case '/project/getProjectFileContent':
      return {
        content: demoState.projectFileContents[Number(payload.id)] || '',
      }
    case '/project/addFile': {
      const id = ++demoState.nextId
      demoState.projectFiles.push({
        id,
        projectId: Number(payload.projectId),
        filename: payload.filename,
        insertTime: now,
        updateTime: now,
      })
      demoState.projectFileContents[id] = payload.content || ''
      return { id }
    }
    case '/project/editFile':
      demoState.projectFileContents[Number(payload.id)] = payload.content || ''
      return {}
    case '/project/removeFile': {
      const idx = demoState.projectFiles.findIndex(
        (f) => f.id === Number(payload.projectFileId)
      )
      if (idx >= 0) demoState.projectFiles.splice(idx, 1)
      return {}
    }
    case '/project/getTaskList': {
      const list = demoState.projectTasks.filter(
        (t) => t.projectId === Number(payload.id)
      )
      return {
        list,
        pagination: { page: 1, rows: 10, total: list.length },
      }
    }
    case '/project/addTask': {
      const id = ++demoState.nextId
      demoState.projectTasks.unshift({
        id,
        projectId: Number(payload.projectId),
        branch: payload.branch,
        commit: payload.commit,
        date: payload.date,
        state: 1,
        isRun: 0,
        creator: 'Admin',
        creatorId: 1,
        editor: 'Admin',
        editorId: 1,
        insertTime: now,
        updateTime: now,
      })
      return { id }
    }
    case '/project/removeTask': {
      const idx = demoState.projectTasks.findIndex(
        (t) => t.id === Number(payload.id)
      )
      if (idx >= 0) demoState.projectTasks.splice(idx, 1)
      return {}
    }
    case '/project/getReviewList':
      return { list: [], pagination: { page: 1, rows: 10, total: 0 } }
    case '/project/getReposFileList':
      return [
        { name: 'cmd', isDir: true, size: 4096 },
        { name: 'config', isDir: true, size: 4096 },
        { name: 'go.mod', isDir: false, size: 1824 },
        { name: 'README.md', isDir: false, size: 4210 },
      ]
    case '/project/getProcessList':
      return {
        list: demoState.projectProcesses.filter(
          (p) => p.projectId === Number(payload.projectId)
        ),
      }
    case '/project/addProcess': {
      const id = ++demoState.nextId
      demoState.projectProcesses.push({
        id,
        projectId: Number(payload.projectId),
        name: payload.name,
        start: payload.start || '',
        stop: payload.stop || '',
        status: payload.status || '',
        restart: payload.restart || '',
        insertTime: now,
        updateTime: now,
      })
      return { id }
    }
    case '/project/editProcess': {
      const item = demoState.projectProcesses.find(
        (p) => p.id === Number(payload.id)
      )
      if (item) Object.assign(item, payload, { updateTime: now })
      return {}
    }
    case '/project/deleteProcess': {
      const idx = demoState.projectProcesses.findIndex(
        (p) => p.id === Number(payload.id)
      )
      if (idx >= 0) demoState.projectProcesses.splice(idx, 1)
      return {}
    }

    // ===== Repository =====
    case '/repository/getBranchList':
      return { list: ['master', 'main', 'develop', 'release/v2.4'] }
    case '/repository/getCommitList':
      return {
        list:
          demoState.commitsByProject[Number(payload.id)] ||
          demoState.commitsByProject[1],
      }
    case '/repository/getTagList':
      return {
        list: demoState.commitsByProject[1].filter((c) => c.tag),
      }
    case '/repository/getFileList':
      return {
        list: [
          { name: 'cmd', mode: 'drwxr-xr-x', isDir: true },
          { name: 'internal', mode: 'drwxr-xr-x', isDir: true },
          { name: 'go.mod', mode: '-rw-r--r--', isDir: false },
          { name: 'README.md', mode: '-rw-r--r--', isDir: false },
        ],
      }
    case '/repository/deleteFile':
      return {}

    // ===== Server =====
    case '/server/getList':
    case '/server/getOption':
      return { list: demoState.servers.map((s) => ({ ...s })) }
    case '/server/getPublicKey':
      return {
        key: 'ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIGoployLiveDemoPublicKeyExample admin@goploy.cn',
      }
    case '/server/getBindProjectList': {
      const sid = Number(payload.id)
      const server = demoState.servers.find((s) => s.id === sid)
      if (!server) return { list: [] }
      return {
        list: demoState.projects
          .filter((p) => p.serverIds.includes(sid))
          .map((project, idx) => ({
            id: sid * 100 + idx,
            projectId: project.id,
            serverId: sid,
            project,
            server,
            insertTime: project.insertTime,
            updateTime: project.updateTime,
          })),
      }
    }
    case '/server/add': {
      const id = ++demoState.nextId
      demoState.servers.push({
        id,
        label: payload.name,
        name: payload.name,
        os: payload.os || 'linux',
        osInfo: 'Ubuntu 22.04 LTS|4|8388608',
        ip: payload.ip,
        port: Number(payload.port) || 22,
        owner: payload.owner || 'root',
        path: payload.path || '/root/.ssh/id_rsa',
        password: '',
        jumpIP: payload.jumpIP || '',
        jumpPort: Number(payload.jumpPort) || 0,
        jumpOwner: payload.jumpOwner || '',
        jumpPath: payload.jumpPath || '',
        jumpPassword: '',
        namespaceId: 1,
        description: payload.description || '',
        state: 1,
        insertTime: now,
        updateTime: now,
      })
      return { id }
    }
    case '/server/edit': {
      const s = demoState.servers.find((item) => item.id === Number(payload.id))
      if (s) Object.assign(s, payload, { updateTime: now })
      return {}
    }
    case '/server/toggle': {
      const s = demoState.servers.find((item) => item.id === Number(payload.id))
      if (s) s.state = Number(payload.state)
      return {}
    }
    case '/server/check':
    case '/server/installAgent':
    case '/server/unbindProject':
    case '/server/transferFile':
      return {}
    case '/server/report':
      return {
        map: generateReportSeries(
          Number(payload.type),
          String(payload.datetimeRange || '')
        ),
      }
    case '/server/getAllMonitor':
      return {
        list: demoState.serverMonitors.filter(
          (m) => m.serverId === Number(payload.serverId)
        ),
      }
    case '/server/addMonitor': {
      const id = ++demoState.nextId
      demoState.serverMonitors.push({
        ...(payload as any),
        id,
        insertTime: now,
        updateTime: now,
      })
      return { id }
    }
    case '/server/editMonitor': {
      const m = demoState.serverMonitors.find(
        (item) => item.id === Number(payload.id)
      )
      if (m) Object.assign(m, payload, { updateTime: now })
      return {}
    }
    case '/server/deleteMonitor': {
      const idx = demoState.serverMonitors.findIndex(
        (item) => item.id === Number(payload.id)
      )
      if (idx >= 0) demoState.serverMonitors.splice(idx, 1)
      return {}
    }
    case '/server/getProcessList':
      // Note: ServerProcessList.request() calls JSON.parse(element.items)
      return {
        list: demoState.serverProcesses.map((p) => ({
          ...p,
          items: JSON.stringify(p.items),
        })),
      }
    case '/server/addProcess': {
      const id = ++demoState.nextId
      demoState.serverProcesses.push({
        id,
        name: payload.name,
        items:
          typeof payload.items === 'string'
            ? JSON.parse(payload.items)
            : payload.items || [],
        InsertTime: now,
        UpdateTime: now,
      })
      return { id }
    }
    case '/server/editProcess': {
      const p = demoState.serverProcesses.find(
        (item) => item.id === Number(payload.id)
      )
      if (p) {
        p.name = payload.name
        p.items =
          typeof payload.items === 'string'
            ? JSON.parse(payload.items)
            : payload.items || []
        p.UpdateTime = now
      }
      return {}
    }
    case '/server/deleteProcess': {
      const idx = demoState.serverProcesses.findIndex(
        (item) => item.id === Number(payload.id)
      )
      if (idx >= 0) demoState.serverProcesses.splice(idx, 1)
      return {}
    }
    case '/server/execProcess':
      return {
        serverId: Number(payload.serverId),
        execRes: true,
        stdout: `[demo] Process command '${payload.name}' executed cleanly.\nActive: active (running)`,
        stderr: '',
      }
    case '/server/execScript': {
      const ids: number[] = Array.isArray(payload.serverIds)
        ? payload.serverIds
        : [1]
      return ids.map((serverId) => {
        const srv =
          demoState.servers.find((s) => s.id === serverId) ??
          demoState.servers[0]
        return {
          serverId,
          execRes: true,
          stderr: '',
          stdout: `[${srv.name}] Executed demo script:\n${String(
            payload.script || ''
          ).trim()}\n--- output ---\nOK (${formatNow()})`,
        }
      })
    }
    case '/server/editFile': {
      const { parentDir, name } = splitPath(String(payload.file || ''))
      const parent = resolveFsNode(parentDir)
      if (parent && parent.isDir && parent.children && name) {
        parent.children[name] = {
          isDir: false,
          mode: parent.children[name]?.mode || '-rw-r--r--',
          modTime: now,
          content: String(payload.content ?? ''),
        }
      }
      return {}
    }
    case '/server/copyFile': {
      const parent = resolveFsNode(String(payload.dir || '/'))
      if (parent?.children && parent.children[payload.srcName]) {
        parent.children[payload.dstName] = JSON.parse(
          JSON.stringify(parent.children[payload.srcName])
        )
        parent.children[payload.dstName].modTime = now
      }
      return {}
    }
    case '/server/renameFile': {
      const parent = resolveFsNode(String(payload.dir || '/'))
      if (parent?.children && parent.children[payload.currentName]) {
        parent.children[payload.newName] = parent.children[payload.currentName]
        delete parent.children[payload.currentName]
      }
      return {}
    }
    case '/server/deleteFile': {
      const { parentDir, name } = splitPath(String(payload.file || ''))
      const parent = resolveFsNode(parentDir)
      if (parent?.children && name) {
        delete parent.children[name]
      }
      return {}
    }
    case '/server/getRemoteCrontabList':
      return {
        list: [
          '0 3 * * * /usr/local/bin/backup-mysql.sh --retain 7',
          '*/5 * * * * /usr/local/bin/health-ping.sh',
        ],
      }
    case '/server/getNginxPath':
      return { path: '/etc/nginx/conf.d' }
    case '/server/getNginxConfigList':
      return { list: listNginxFiles() }
    case '/server/getNginxConfigContent':
      return { content: demoState.nginxConfigs[String(payload.filename)] || '' }
    case '/server/editNginxConfig':
      demoState.nginxConfigs[String(payload.filename)] = String(
        payload.content ?? ''
      )
      return {}
    case '/server/copyNginxConfig':
      demoState.nginxConfigs[String(payload.dstName)] =
        demoState.nginxConfigs[String(payload.srcName)] || ''
      return {}
    case '/server/renameNginxConfig':
      demoState.nginxConfigs[String(payload.newName)] =
        demoState.nginxConfigs[String(payload.currentName)] || ''
      delete demoState.nginxConfigs[String(payload.currentName)]
      return {}
    case '/server/deleteNginxConfig': {
      const name =
        String(payload.file || '')
          .split('/')
          .pop() || ''
      delete demoState.nginxConfigs[name]
      return {}
    }
    case '/server/manageNginx':
      return {
        execRes: true,
        output: `nginx: the configuration file /etc/nginx/nginx.conf syntax is ok\nnginx: configuration file /etc/nginx/nginx.conf test is successful\n[demo] '${payload.command}' completed.`,
      }

    // ===== Monitor =====
    case '/monitor/getList':
      return {
        list: demoState.monitors.map((m) => ({
          ...m,
          target: m.target ? { ...m.target } : { items: [], timeout: 5 },
        })),
      }
    case '/monitor/add': {
      const id = ++demoState.nextId
      demoState.monitors.push({
        ...(payload as any),
        id,
        namespaceId: 1,
        target:
          typeof payload.target === 'string'
            ? JSON.parse(payload.target)
            : payload.target || { items: [], timeout: 5 },
        errorContent: '',
        state: 1,
        insertTime: now,
        updateTime: now,
      })
      return { id }
    }
    case '/monitor/edit': {
      const m = demoState.monitors.find(
        (item) => item.id === Number(payload.id)
      )
      if (m) {
        Object.assign(m, payload, {
          target:
            typeof payload.target === 'string'
              ? JSON.parse(payload.target)
              : payload.target || { items: [], timeout: 5 },
          updateTime: now,
        })
      }
      return {}
    }
    case '/monitor/remove': {
      const idx = demoState.monitors.findIndex(
        (item) => item.id === Number(payload.id)
      )
      if (idx >= 0) demoState.monitors.splice(idx, 1)
      return {}
    }
    case '/monitor/toggle': {
      const m = demoState.monitors.find(
        (item) => item.id === Number(payload.id)
      )
      if (m) m.state = Number(payload.state)
      return {}
    }
    case '/monitor/check':
      return { message: 'Health check passed (HTTP 200, 18ms)' }

    // ===== Cron =====
    case '/cron/getList': {
      const serverId = Number(payload.serverId)
      return {
        list: serverId
          ? demoState.crons.filter((c) => c.serverId === serverId)
          : demoState.crons,
      }
    }
    case '/cron/getLogs':
      return {
        list: demoState.cronLogs.filter(
          (l) => l.cronId === Number(payload.cronId)
        ),
      }
    case '/cron/add': {
      const id = ++demoState.nextId
      demoState.crons.push({
        id,
        serverId: Number(payload.serverId) || 1,
        expression: payload.expression,
        command: payload.command,
        singleMode: Number(payload.singleMode) || 0,
        logLevel: Number(payload.logLevel) || 1,
        description: payload.description || '',
        creator: 'Admin',
        creatorId: 1,
        editor: 'Admin',
        editorId: 1,
        state: 1,
        InsertTime: now,
        UpdateTime: now,
      })
      return { id }
    }
    case '/cron/edit': {
      const c = demoState.crons.find((item) => item.id === Number(payload.id))
      if (c) Object.assign(c, payload, { UpdateTime: now })
      return {}
    }
    case '/cron/remove': {
      const idx = demoState.crons.findIndex(
        (item) => item.id === Number(payload.id)
      )
      if (idx >= 0) demoState.crons.splice(idx, 1)
      return {}
    }

    // ===== Namespace & Role =====
    case '/namespace/getList':
      return { list: [...demoState.namespaces] }
    case '/namespace/getOption':
      return {
        list: demoState.namespaceUsers.filter((u) => u.userId === 1),
      }
    case '/namespace/getUserOption':
      return {
        list: demoState.namespaceUsers.filter((u) => u.namespaceId === 1),
      }
    case '/namespace/getBindUserList':
      return {
        list: demoState.namespaceUsers.filter(
          (u) => u.namespaceId === Number(payload.id)
        ),
      }
    case '/namespace/add': {
      const id = ++demoState.nextId
      demoState.namespaces.push({
        id,
        name: payload.name,
        userId: 1,
        insertTime: now,
        updateTime: now,
      })
      return { id }
    }
    case '/namespace/edit': {
      const ns = demoState.namespaces.find(
        (item) => item.id === Number(payload.id)
      )
      if (ns) {
        ns.name = payload.name
        ns.updateTime = now
      }
      return {}
    }
    case '/namespace/addUser': {
      const ns = demoState.namespaces.find(
        (item) => item.id === Number(payload.namespaceId)
      )
      const role = demoState.roles.find((r) => r.id === Number(payload.roleId))
      const userIds: number[] = Array.isArray(payload.userIds)
        ? payload.userIds
        : []
      for (const uid of userIds) {
        const user = demoState.users.find((u) => u.id === uid)
        if (!user) continue
        demoState.namespaceUsers.push({
          id: ++demoState.nextId,
          namespaceId: Number(payload.namespaceId),
          namespaceName: ns?.name || 'goploy-demo',
          userId: user.id,
          userName: user.name,
          roleId: Number(payload.roleId),
          roleName: role?.name || 'developer',
          insertTime: now,
          updateTime: now,
        })
      }
      return {}
    }
    case '/namespace/removeUser': {
      const idx = demoState.namespaceUsers.findIndex(
        (item) => item.id === Number(payload.namespaceUserId)
      )
      if (idx >= 0) demoState.namespaceUsers.splice(idx, 1)
      return {}
    }
    case '/role/getList':
    case '/role/getOption':
      return { list: [...demoState.roles] }
    case '/role/add': {
      const id = ++demoState.nextId
      demoState.roles.push({
        id,
        name: payload.name,
        description: payload.description || '',
        insertTime: now,
        updateTime: now,
      })
      demoState.rolePermissions[id] = []
      return { id }
    }
    case '/role/edit': {
      const r = demoState.roles.find((item) => item.id === Number(payload.id))
      if (r) Object.assign(r, payload, { updateTime: now })
      return {}
    }
    case '/role/remove': {
      const idx = demoState.roles.findIndex(
        (item) => item.id === Number(payload.id)
      )
      if (idx >= 0) demoState.roles.splice(idx, 1)
      return {}
    }
    case '/role/getPermissionList':
      return { list: [...demoState.permissions] }
    case '/role/getPermissionBindings':
      return { list: demoState.rolePermissions[Number(payload.roleId)] || [] }
    case '/role/changePermission': {
      const roleId = Number(payload.roleId)
      const ids: number[] = Array.isArray(payload.permissionIds)
        ? payload.permissionIds
        : []
      demoState.rolePermissions[roleId] = ids.map((permissionId, i) => ({
        id: roleId * 1000 + i,
        roleId,
        permissionId,
      }))
      return {}
    }

    // ===== Template & Notification =====
    case '/template/getOption':
      return { list: [...demoState.templates] }
    case '/template/add': {
      const id = ++demoState.nextId
      demoState.templates.push({
        id,
        name: payload.name,
        content: payload.content,
        description: payload.description || '',
        insertTime: now,
        updateTime: now,
      })
      return { id }
    }
    case '/template/remove': {
      const idx = demoState.templates.findIndex(
        (t) => t.id === Number(payload.id)
      )
      if (idx >= 0) demoState.templates.splice(idx, 1)
      return {}
    }
    case '/notification/getList':
      return { list: [...demoState.notifications] }
    case '/notification/edit': {
      const n = demoState.notifications.find(
        (item) => item.id === Number(payload.id)
      )
      if (n) {
        n.template = payload.template
        n.updateTime = now
      }
      return {}
    }

    // ===== Logs =====
    case '/log/getLoginLogList': {
      const list = demoState.loginLogs.filter(
        (l) => !payload.account || l.account.includes(String(payload.account))
      )
      return { list: paginate(list, payload.page, payload.rows) }
    }
    case '/log/getLoginLogTotal': {
      const list = demoState.loginLogs.filter(
        (l) => !payload.account || l.account.includes(String(payload.account))
      )
      return { total: list.length }
    }
    case '/log/getOperationLogList':
      return {
        list: paginate(demoState.operationLogs, payload.page, payload.rows),
      }
    case '/log/getOperationLogTotal':
      return { total: demoState.operationLogs.length }
    case '/log/getPublishLogList': {
      const list = getPublishLogs().filter(
        (l) =>
          (!payload.projectName ||
            l.projectName.includes(String(payload.projectName))) &&
          (!payload.username ||
            l.publisherName.includes(String(payload.username)))
      )
      return { list: paginate(list, payload.page, payload.rows) }
    }
    case '/log/getPublishLogTotal':
      return { total: getPublishLogs().length }
    case '/log/getSftpLogList':
      return {
        list: paginate(demoState.sftpLogs, payload.page, payload.rows),
      }
    case '/log/getSftpLogTotal':
      return { total: demoState.sftpLogs.length }
    case '/log/getTerminalLogList':
      return {
        list: paginate(demoState.terminalLogs, payload.page, payload.rows),
      }
    case '/log/getTerminalLogTotal':
      return { total: demoState.terminalLogs.length }

    default:
      return {}
  }
}

export const demoAdapter: AxiosAdapter = async (config) => {
  const path = normalizePath(config.url)
  const payload = parseBody(config)
  await new Promise((resolve) => window.setTimeout(resolve, 60))
  const data = handleDemoRoute(path, payload)
  return ok(config, data)
}

export function installDemoFetch(): void {
  const nativeFetch = window.fetch.bind(window)
  window.fetch = async (input: RequestInfo | URL, init?: RequestInit) => {
    const rawUrl =
      typeof input === 'string'
        ? input
        : input instanceof URL
        ? input.toString()
        : input.url
    const parsed = new URL(rawUrl, window.location.href)

    if (parsed.pathname.includes('/server/previewFile')) {
      const file = parsed.searchParams.get('file') || ''
      const node = resolveFsNode(file)
      return new Response(node?.content ?? '', {
        status: 200,
        headers: { 'content-type': 'text/plain; charset=utf-8' },
      })
    }

    if (parsed.pathname.includes('/server/uploadFile')) {
      const dir = parsed.searchParams.get('filePath') || '/'
      const parent = resolveFsNode(dir)
      if (parent?.isDir && parent.children && init?.body instanceof FormData) {
        const uploaded = init.body.get('file')
        if (uploaded instanceof File) {
          const text = await uploaded.text().catch(() => '[binary file]')
          parent.children[uploaded.name] = {
            isDir: false,
            mode: '-rw-r--r--',
            modTime: formatNow(),
            content: text,
          }
        }
      }
      return new Response(JSON.stringify({ code: 0, message: '', data: {} }), {
        status: 200,
        headers: { 'content-type': 'application/json' },
      })
    }

    if (parsed.pathname.includes('/log/getTerminalRecord')) {
      return new Response(buildDemoAsciinemaCast(), {
        status: 200,
        headers: { 'content-type': 'text/plain; charset=utf-8' },
      })
    }

    return nativeFetch(input, init)
  }
}
