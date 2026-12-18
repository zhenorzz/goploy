<template>
  <el-row class="app-container terminal-page">
    <div class="header">
      <el-scrollbar class="nav-scrollbar">
        <div class="nav">
          <div
            v-for="(item, index) in terminalList"
            :key="item.uuid"
            class="nav-item"
            :class="{
              'nav-item-selected': item.uuid === currentTerminalUUID,
            }"
            @click="selectTerminal(item)"
          >
            <span
              class="nav-item-status"
              :class="`is-${item.status}`"
              :title="item.status"
            />
            <span class="nav-item-serial">{{ index + 1 }}</span>
            <span class="nav-item-name" :title="item.server.label">
              {{ item.server.label }}
            </span>
            <button
              type="button"
              class="nav-item-close"
              title="Close"
              @click.stop="deleteTerminal(item, index)"
            >
              <el-icon :size="12"><Close /></el-icon>
            </button>
          </div>
          <div class="nav-plus">
            <el-select
              v-model="serverId"
              style="width: 210px"
              filterable
              clearable
              :placeholder="`+ ${$t('server')}`"
              @change="selectServer"
            >
              <el-option
                v-for="item in serverOption"
                :key="item.id"
                :label="item.label"
                :value="item.id"
              />
            </el-select>
          </div>
        </div>
      </el-scrollbar>
      <div v-if="currentTerminal" class="toolbar">
        <el-tooltip content="Reconnect" placement="bottom">
          <button
            type="button"
            class="toolbar-btn"
            :class="{
              'is-warning': currentTerminal.status === 'disconnected',
            }"
            @click="reconnectCurrent"
          >
            <el-icon :size="14"><RefreshRight /></el-icon>
          </button>
        </el-tooltip>
        <el-tooltip content="Clear" placement="bottom">
          <button type="button" class="toolbar-btn" @click="clearCurrent">
            <el-icon :size="14"><Delete /></el-icon>
          </button>
        </el-tooltip>
      </div>
    </div>
    <div class="terminal">
      <div v-if="terminalList.length === 0" class="terminal-empty">
        <el-icon :size="36" class="terminal-empty-icon"><Monitor /></el-icon>
        <div class="terminal-empty-title">Web SSH Terminal</div>
        <div class="terminal-empty-desc">
          Select a server from the top bar to open a new terminal session
        </div>
      </div>
      <div
        v-for="item in terminalList"
        v-show="item.uuid === currentTerminalUUID"
        :key="item.uuid"
        :ref="
          (el) => {
            if (el) {
              terminalRefs[item.uuid] = el as HTMLDivElement
            }
          }
        "
        class="terminal-pane"
      ></div>
    </div>
    <div class="footer">
      <span class="footer-prefix">ALL &gt;</span>
      <el-input
        v-model="command"
        :disabled="terminalList.length === 0"
        placeholder="Click here to broadcast command to all open terminals (Enter to send)"
        class="terminal-cmd"
        @keyup.enter="enterCommand"
      />
    </div>
  </el-row>
</template>
<script lang="ts" setup>
import '@xterm/xterm/css/xterm.css'
import { Close, Delete, Monitor, RefreshRight } from '@element-plus/icons-vue'
import { ServerOption, ServerData } from '@/api/server'
import { xterm, type TerminalStatus } from './xterm'
import {
  computed,
  markRaw,
  nextTick,
  onBeforeUnmount,
  ref,
  type Raw,
} from 'vue'

defineOptions({ name: 'ServerTerminal' })

interface TerminalTab {
  uuid: number
  xterm?: Raw<xterm>
  server: ServerData
  status: TerminalStatus
}

const terminalList = ref<TerminalTab[]>([])
const currentTerminalUUID = ref(0)
const serverOption = ref<ServerOption['datagram']['list']>([])
const serverId = ref('')
const command = ref('')
const terminalRefs: Record<number, HTMLDivElement> = {}

const currentTerminal = computed(() =>
  terminalList.value.find((item) => item.uuid === currentTerminalUUID.value)
)

getServerOption()

onBeforeUnmount(() => {
  for (const terminal of terminalList.value) {
    terminal.xterm?.close()
  }
})

function getServerOption() {
  new ServerOption().request().then((response) => {
    serverOption.value = response.data.list
  })
}

function selectServer(value: number) {
  if (!value) return
  const server = serverOption.value.find((_) => _.id === value)
  if (!server) return
  const uuid =
    terminalList.value.length === 0
      ? 1
      : terminalList.value[terminalList.value.length - 1].uuid + 1
  currentTerminalUUID.value = uuid
  const tab: TerminalTab = { uuid, server, status: 'connecting' }
  terminalList.value.push(tab)
  serverId.value = ''
  nextTick(() => {
    const el = terminalRefs[uuid]
    if (!el) return
    const target = terminalList.value.find((item) => item.uuid === uuid)
    if (!target) return
    const instance = markRaw(
      new xterm(el, server.id, {
        onStatusChange: (status) => {
          target.status = status
        },
      })
    )
    target.xterm = instance
    instance.connect()
  })
}

function selectTerminal(terminal: TerminalTab) {
  currentTerminalUUID.value = terminal.uuid
  nextTick(() => {
    terminal.xterm?.focus()
  })
}

function deleteTerminal(terminal: TerminalTab, index: number) {
  terminal.xterm?.close()
  delete terminalRefs[terminal.uuid]
  terminalList.value.splice(index, 1)
  if (currentTerminalUUID.value === terminal.uuid) {
    const next = terminalList.value[terminalList.value.length - 1]
    currentTerminalUUID.value = next ? next.uuid : 0
    if (next) {
      nextTick(() => {
        next.xterm?.focus()
      })
    }
  }
}

function reconnectCurrent() {
  currentTerminal.value?.xterm?.reconnect()
}

function clearCurrent() {
  currentTerminal.value?.xterm?.clear()
}

function enterCommand() {
  if (!command.value) return
  terminalList.value.forEach((terminal) => {
    terminal.xterm?.send(command.value + '\n')
  })
  command.value = ''
}
</script>

<style lang="scss" scoped>
.terminal-page {
  flex-direction: column;
  flex-wrap: nowrap;
  overflow: hidden;
  border-radius: 4px;
  border: 1px solid #243240;
  background: #1d2935;
}

.header {
  display: flex;
  align-items: center;
  width: 100%;
  height: 44px;
  flex-shrink: 0;
  background: #0e0f12;
  border-bottom: 1px solid #243240;
}

.nav-scrollbar {
  flex: 1;
  min-width: 0;
}

.nav {
  display: flex;
  align-items: center;
  height: 43px;
  flex-wrap: nowrap;
  &-item {
    display: flex;
    align-items: center;
    gap: 6px;
    color: #9aa5b1;
    font-size: 13px;
    flex-shrink: 0;
    width: 195px;
    height: 43px;
    padding: 0 10px;
    cursor: pointer;
    border-right: 1px solid #1e2730;
    border-top: 2px solid transparent;
    transition: background-color 0.15s, color 0.15s;
    &:hover {
      color: #e5eaf3;
      background: #161d25;
    }
    &-status {
      width: 7px;
      height: 7px;
      border-radius: 50%;
      flex-shrink: 0;
      &.is-connected {
        background: #67c23a;
      }
      &.is-connecting {
        background: #e6a23c;
        animation: terminal-pulse 1.2s ease-in-out infinite;
      }
      &.is-disconnected {
        background: #f56c6c;
      }
    }
    &-serial {
      color: #6b7785;
      font-size: 12px;
      font-weight: 600;
      flex-shrink: 0;
    }
    &-name {
      flex: 1;
      text-overflow: ellipsis;
      overflow: hidden;
      white-space: nowrap;
    }
    &-close {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      width: 20px;
      height: 20px;
      padding: 0;
      border: none;
      border-radius: 4px;
      background: transparent;
      color: #8c99a6;
      cursor: pointer;
      flex-shrink: 0;
      &:hover {
        background: rgba(255, 255, 255, 0.1);
        color: #ffffff;
      }
    }
    &-selected {
      color: #f0f4f8;
      background: #1d2935;
      border-top-color: #409eff;
      &:hover {
        background: #1d2935;
      }
    }
  }
  &-plus {
    display: flex;
    align-items: center;
    padding: 0 6px;
    flex-shrink: 0;
  }
}

.toolbar {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 0 10px;
  flex-shrink: 0;
  border-left: 1px solid #1e2730;
  &-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 28px;
    height: 28px;
    padding: 0 6px;
    border: none;
    border-radius: 4px;
    background: transparent;
    color: #9aa5b1;
    cursor: pointer;
    transition: background-color 0.15s, color 0.15s;
    &:hover:not(:disabled) {
      background: rgba(255, 255, 255, 0.08);
      color: #f0f4f8;
    }
    &.is-warning {
      color: #e6a23c;
      background: rgba(230, 162, 60, 0.14);
    }
  }
}

.terminal {
  flex: 1;
  min-height: 0;
  width: 100%;
  padding: 10px;
  overflow: hidden;
  background: #1d2935;
  &-pane {
    width: 100%;
    height: 100%;
  }
  &-empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 100%;
    color: #8c99a6;
    user-select: none;
    &-icon {
      color: #4b5d70;
      margin-bottom: 12px;
    }
    &-title {
      font-size: 15px;
      font-weight: 600;
      color: #c5d1de;
      margin-bottom: 6px;
    }
    &-desc {
      font-size: 13px;
      color: #7c8c9e;
    }
  }
}

.footer {
  display: flex;
  align-items: center;
  height: 36px;
  flex-shrink: 0;
  width: 100%;
  padding: 0 8px;
  background: #0e0f12;
  border-top: 1px solid #243240;
  &-prefix {
    font-family: Consolas, Menlo, Monaco, monospace;
    font-size: 12px;
    font-weight: 600;
    color: #6b7785;
    margin-right: 6px;
    flex-shrink: 0;
    user-select: none;
  }
}

@keyframes terminal-pulse {
  0%,
  100% {
    opacity: 1;
  }
  50% {
    opacity: 0.3;
  }
}

@media only screen and (max-device-width: 992px) {
  .terminal {
    width: calc(100vw - 40px);
  }
}
</style>
<style lang="scss">
@use '@/styles/mixin.scss' as *;
.xterm .xterm-viewport {
  overflow: auto;
  @include scrollBar();
}
.nav-popover.el-popper {
  background: #0e0f12;
  border-color: #0e0f12;
}
.terminal-cmd {
  flex: 1;
  .el-input {
    &__wrapper {
      background-color: #0e0f12 !important;
      border-color: transparent !important;
      box-shadow: none !important;
      padding: 0 6px !important;
    }
    &__inner {
      color: #f0f2f5 !important;
      font-family: Consolas, Menlo, Monaco, monospace;
      font-size: 13px;
    }
  }
}

.nav-plus {
  .el-select__wrapper {
    border-radius: 4px !important;
    box-shadow: none !important;
    background-color: #161b22 !important;
    border: 1px solid #243240 !important;
    height: 30px !important;
    min-height: 30px !important;
  }
  .el-select__placeholder,
  .el-select__input {
    color: #c5d1de !important;
  }
}
</style>
