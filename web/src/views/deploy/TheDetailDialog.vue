<template>
  <el-dialog
    v-model="dialogVisible"
    :fullscreen="appStore.isMobile"
    width="78%"
    class="deploy-detail-dialog"
    @close="onClose"
  >
    <template #header>
      <div class="dialog-header">
        <span class="dialog-header-title">{{ $t('detail') }}</span>
        <template v-if="projectRow.name">
          <span class="dialog-header-sep">/</span>
          <span class="dialog-header-project">{{ projectRow.name }}</span>
          <span
            class="env-badge"
            :class="getEnvClass(projectRow.environment || 0)"
          >
            {{ $t(`envOption[${projectRow.environment || 0}]`) }}
          </span>
        </template>
      </div>
    </template>

    <div class="detail-layout" :class="{ 'is-mobile': appStore.isMobile }">
      <div v-if="showPreivew" v-loading="filterloading" class="publish-preview">
        <div class="preview-toolbar">
          <el-popover
            :visible="filterInpurtVisible"
            placement="bottom-start"
            width="320"
          >
            <div class="filter-popover-header">
              <span class="filter-popover-title">{{
                $t('deployPage.filter')
              }}</span>
              <el-button
                type="primary"
                link
                :icon="Close"
                style="color: var(--el-text-color-secondary)"
                @click="filterInpurtVisible = false"
              />
            </div>
            <div class="filter-row">
              <label class="publish-filter-label">{{ $t('user') }}</label>
              <el-select
                v-model="filterParams.userId"
                style="flex: 1"
                clearable
              >
                <el-option
                  v-for="item in userOption"
                  :key="item.userId"
                  :label="item.userName"
                  :value="item.userId"
                />
              </el-select>
            </div>
            <div class="filter-row">
              <label class="publish-filter-label">{{
                $t('deployPage.commit')
              }}</label>
              <el-input
                v-model.trim="filterParams.commit"
                autocomplete="off"
                style="flex: 1"
                :placeholder="$t('deployPage.commit')"
              />
            </div>
            <div class="filter-row">
              <label class="publish-filter-label">{{ $t('branch') }}</label>
              <el-input
                v-model.trim="filterParams.branch"
                autocomplete="off"
                style="flex: 1"
                :placeholder="$t('branch')"
              />
            </div>
            <div class="filter-row">
              <label class="publish-filter-label">{{ $t('filename') }}</label>
              <el-input
                v-model.trim="filterParams.filename"
                autocomplete="off"
                style="flex: 1"
                :placeholder="$t('filename')"
              />
            </div>
            <div class="filter-row">
              <label class="publish-filter-label">{{ $t('state') }}</label>
              <el-select v-model="filterParams.state" style="flex: 1" clearable>
                <el-option :label="$t('success')" :value="1" />
                <el-option :label="$t('fail')" :value="0" />
              </el-select>
            </div>
            <div class="filter-row">
              <label class="publish-filter-label">{{ $t('commitDate') }}</label>
              <el-date-picker
                v-model="filterParams.commitDate"
                :shortcuts="shortcuts"
                type="daterange"
                format="YYYY-MM-DD"
                range-separator="-"
                :start-placeholder="$t('startDate')"
                :end-placeholder="$t('endDate')"
                :default-time="[
                  new Date(2000, 1, 1, 0, 0, 0),
                  new Date(2000, 2, 1, 23, 59, 59),
                ]"
                style="flex: 1"
              />
            </div>
            <div class="filter-row">
              <label class="publish-filter-label">
                {{ $t('deployDate') }}
              </label>
              <el-date-picker
                v-model="filterParams.deployDate"
                :shortcuts="shortcuts"
                type="daterange"
                format="YYYY-MM-DD"
                range-separator="-"
                :start-placeholder="$t('startDate')"
                :end-placeholder="$t('endDate')"
                :default-time="[
                  new Date(2000, 1, 1, 0, 0, 0),
                  new Date(2000, 2, 1, 23, 59, 59),
                ]"
                style="flex: 1"
              />
            </div>
            <div class="filter-popover-footer">
              <el-button size="small" @click="clearFilterParams">
                {{ $t('clear') }}
              </el-button>
              <el-button
                :loading="filterloading"
                size="small"
                type="primary"
                @click="searchPreviewList"
              >
                {{ $t('search') }}
              </el-button>
            </div>
            <template #reference>
              <el-button
                :icon="Search"
                :loading="filterloading"
                style="flex: 1"
                @click="filterInpurtVisible = !filterInpurtVisible"
              >
                {{ $t('deployPage.filter') }} ({{ filterlength }})
              </el-button>
            </template>
          </el-popover>
          <el-tooltip :content="$t('serverPage.refresh')" placement="top">
            <el-button :icon="Refresh" @click="searchPreviewList" />
          </el-tooltip>
        </div>

        <div class="history-list">
          <div
            v-for="item in gitTraceList"
            :key="item.token"
            class="history-item"
            :class="{ 'is-selected': publishToken === item.token }"
            @click="selectTrace(item.token)"
          >
            <div class="history-item-top">
              <div class="history-item-main">
                <el-icon
                  v-if="isTraceDeploying(item)"
                  class="is-loading history-status-icon is-deploying"
                >
                  <Loading />
                </el-icon>
                <span
                  v-else
                  class="history-status-dot"
                  :class="isTraceSuccess(item) ? 'is-success' : 'is-fail'"
                />
                <span
                  class="history-commit"
                  :title="getTraceCommitText(item) || item.token"
                >
                  {{ formatTraceCommit(item) }}
                </span>
              </div>
              <div class="history-item-right">
                <span class="history-duration">
                  {{ getTimeDiff(item.updateTime, item.insertTime) }}
                </span>
                <el-tooltip
                  v-if="canRebuild"
                  :content="$t('deployPage.rebuild')"
                  placement="top"
                >
                  <button
                    type="button"
                    class="history-rebuild-btn"
                    @click.stop="rebuild(item)"
                  >
                    <el-icon :size="13"><RefreshLeft /></el-icon>
                  </button>
                </el-tooltip>
              </div>
            </div>
            <div class="history-item-bottom">
              <span class="history-publisher" :title="item.publisherName">
                {{ item.publisherName }}
              </span>
              <span class="history-time" :title="item.insertTime">
                {{ formatShortTime(item.insertTime) }}
              </span>
            </div>
          </div>
          <el-empty
            v-if="!filterloading && gitTraceList.length === 0"
            :description="$t('serverPage.sftpNoResult')"
            :image-size="56"
          />
        </div>

        <div class="preview-pagination">
          <el-pagination
            v-model:current-page="pagination.page"
            :total="pagination.total"
            :page-size="pagination.rows"
            size="small"
            layout="total, prev, next"
            @current-change="handlePageChange"
          />
        </div>
      </div>

      <div v-loading="traceLoading" class="project-detail">
        <el-empty
          v-if="!traceLoading && !hasAnyTrace"
          :description="$t('deployPage.noDetail')"
          :image-size="68"
        />

        <!-- Pull stage -->
        <div v-if="localTraceList[PublishTraceType.Pull]" class="step-card">
          <div class="step-header">
            <div class="step-header-left">
              <span
                class="step-badge"
                :class="
                  localTraceList[PublishTraceType.Pull][0].state === 1
                    ? 'is-success'
                    : 'is-fail'
                "
              >
                {{
                  localTraceList[PublishTraceType.Pull][0].state === 1
                    ? '✓'
                    : '✕'
                }}
              </span>
              <span class="step-title is-capitalize">
                {{ projectRow.repoType }}
              </span>
              <span class="step-duration">
                {{
                  getTimeDiff(
                    localTraceList[PublishTraceType.Pull][0].updateTime,
                    localTraceList[PublishTraceType.Pull][0].insertTime
                  )
                }}
              </span>
            </div>
            <span class="step-time">
              {{ localTraceList[PublishTraceType.Pull][0].updateTime }}
            </span>
          </div>
          <div class="step-body">
            <template
              v-if="localTraceList[PublishTraceType.Pull][0].state !== 0"
            >
              <div class="git-meta-grid">
                <div class="git-meta-item">
                  <span class="git-meta-label">{{ $t('branch') }}</span>
                  <span class="git-meta-value is-mono">
                    {{ localTraceList[PublishTraceType.Pull][0]['branch'] }}
                  </span>
                </div>
                <div class="git-meta-item">
                  <span class="git-meta-label">{{
                    $t('deployPage.author')
                  }}</span>
                  <span class="git-meta-value">
                    {{ localTraceList[PublishTraceType.Pull][0]['author'] }}
                  </span>
                </div>
                <div class="git-meta-item is-full">
                  <span class="git-meta-label">{{
                    $t('deployPage.commit')
                  }}</span>
                  <span class="git-meta-value is-mono">
                    <RepoURL
                      :url="projectRow.url"
                      :suffix="`/commit/${
                        localTraceList[PublishTraceType.Pull][0]['commit']
                      }`"
                      :text="localTraceList[PublishTraceType.Pull][0]['commit']"
                    />
                  </span>
                </div>
                <div class="git-meta-item">
                  <span class="git-meta-label">{{ $t('message') }}</span>
                  <span class="git-meta-value">
                    {{ localTraceList[PublishTraceType.Pull][0]['message'] }}
                  </span>
                </div>
                <div class="git-meta-item">
                  <span class="git-meta-label">{{ $t('time') }}</span>
                  <span class="git-meta-value is-mono is-nowrap">
                    {{
                      localTraceList[PublishTraceType.Pull][0]['timestamp']
                        ? parseTime(
                            localTraceList[PublishTraceType.Pull][0][
                              'timestamp'
                            ]
                          )
                        : '-'
                    }}
                  </span>
                </div>
              </div>
              <div
                v-if="localTraceList[PublishTraceType.Pull][0]['diff']"
                class="log-terminal"
              >
                <div class="log-terminal-bar">
                  <span>{{ $t('deployPage.diff') }}</span>
                  <button
                    type="button"
                    class="log-copy-btn"
                    :title="$t('deployPage.copyLog')"
                    @click="
                      copyText(localTraceList[PublishTraceType.Pull][0]['diff'])
                    "
                  >
                    <el-icon :size="12"><CopyDocument /></el-icon>
                  </button>
                </div>
                <pre class="log-terminal-output"><template
                  v-for="(line, lineIdx) in parseDiffLines(
                    localTraceList[PublishTraceType.Pull][0]['diff']
                  )"
                  :key="lineIdx"
                ><span
                    v-for="(seg, segIdx) in line"
                    :key="segIdx"
                    :class="seg.cls"
                  >{{ seg.text }}</span
                >{{ '\n' }}</template></pre>
              </div>
            </template>
            <div v-else class="log-terminal is-error">
              <div class="log-terminal-bar">
                <span>{{ $t('error') }}</span>
                <button
                  type="button"
                  class="log-copy-btn"
                  :title="$t('deployPage.copyLog')"
                  @click="
                    copyText(localTraceList[PublishTraceType.Pull][0].detail)
                  "
                >
                  <el-icon :size="12"><CopyDocument /></el-icon>
                </button>
              </div>
              <pre class="log-terminal-output is-error">{{
                localTraceList[PublishTraceType.Pull][0].detail
              }}</pre>
            </div>
          </div>
        </div>

        <!-- After Pull stage -->
        <div
          v-if="localTraceList[PublishTraceType.AfterPull]"
          class="step-card"
        >
          <div class="step-header">
            <div class="step-header-left">
              <span
                class="step-badge"
                :class="
                  isStageSuccess(localTraceList[PublishTraceType.AfterPull])
                    ? 'is-success'
                    : 'is-fail'
                "
              >
                {{
                  isStageSuccess(localTraceList[PublishTraceType.AfterPull])
                    ? '✓'
                    : '✕'
                }}
              </span>
              <span class="step-title">{{ $t('deployPage.afterPull') }}</span>
              <span class="step-duration">
                {{
                  getStageDuration(localTraceList[PublishTraceType.AfterPull])
                }}
              </span>
            </div>
            <span class="step-time">
              {{
                localTraceList[PublishTraceType.AfterPull][
                  localTraceList[PublishTraceType.AfterPull].length - 1
                ].updateTime
              }}
            </span>
          </div>
          <div class="step-body">
            <div
              v-for="(trace, traceKey) in localTraceList[
                PublishTraceType.AfterPull
              ]"
              :key="trace.id || traceKey"
              class="sub-step"
            >
              <div v-if="trace.step" class="sub-step-header">
                <span class="sub-step-name">{{ trace.step }}</span>
                <span class="step-time">{{ trace.updateTime }}</span>
              </div>
              <div
                v-loading="traceDetail[trace.id] === ''"
                class="log-terminal"
                :class="{ 'is-error': trace.state === 0 }"
              >
                <div class="log-terminal-bar">
                  <span>$ Script</span>
                  <button
                    type="button"
                    class="log-copy-btn"
                    :title="$t('deployPage.copyLog')"
                    @click="copyTraceLog(trace, trace.script)"
                  >
                    <el-icon :size="12"><CopyDocument /></el-icon>
                  </button>
                </div>
                <pre v-if="trace.script" class="log-terminal-cmd">{{
                  trace.script.trim()
                }}</pre>
                <div class="log-terminal-out-wrap">
                  <span class="log-prompt">[goploy ~]#</span>
                  <el-button
                    v-if="trace.state === 1 && !(trace.id in traceDetail)"
                    type="primary"
                    link
                    size="small"
                    @click="getPublishTraceDetail(trace)"
                  >
                    {{ $t('deployPage.showDetail') }}
                  </el-button>
                  <pre
                    v-else-if="traceDetail[trace.id]"
                    class="log-terminal-output"
                    :class="{ 'is-error': trace.state === 0 }"
                    >{{ traceDetail[trace.id] }}</pre
                  >
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Remote servers stages -->
        <div
          v-if="Object.keys(remoteTraceList).length > 0"
          class="remote-tabs-wrap"
        >
          <el-tabs v-model="activeRomoteTracePane" class="remote-tabs">
            <el-tab-pane
              v-for="(item, serverName) in remoteTraceList"
              :key="serverName"
              :name="serverName"
            >
              <template #label>
                <span class="server-tab-label">
                  <span
                    class="server-tab-dot"
                    :class="isServerSuccess(item) ? 'is-success' : 'is-fail'"
                  />
                  <span>{{ serverName }}</span>
                </span>
              </template>

              <div class="server-stage-list">
                <div v-for="(traceList, key) in item" :key="key">
                  <div
                    v-if="Number(key) === PublishTraceType.BeforeDeploy"
                    class="step-card"
                  >
                    <div class="step-header">
                      <div class="step-header-left">
                        <span
                          class="step-badge"
                          :class="
                            isStageSuccess(traceList) ? 'is-success' : 'is-fail'
                          "
                        >
                          {{ isStageSuccess(traceList) ? '✓' : '✕' }}
                        </span>
                        <span class="step-title">{{
                          $t('deployPage.beforeDeploy')
                        }}</span>
                        <span class="step-duration">
                          {{ getStageDuration(traceList) }}
                        </span>
                      </div>
                      <span class="step-time">
                        {{ traceList[traceList.length - 1].updateTime }}
                      </span>
                    </div>
                    <div class="step-body">
                      <div
                        v-for="(trace, traceKey) in traceList"
                        :key="trace.id || traceKey"
                        class="sub-step"
                      >
                        <div v-if="trace.step" class="sub-step-header">
                          <span class="sub-step-name">{{ trace.step }}</span>
                          <span class="step-time">{{ trace.updateTime }}</span>
                        </div>
                        <div
                          v-loading="traceDetail[trace.id] === ''"
                          class="log-terminal"
                          :class="{ 'is-error': trace.state === 0 }"
                        >
                          <div class="log-terminal-bar">
                            <span>$ Script</span>
                            <button
                              type="button"
                              class="log-copy-btn"
                              :title="$t('deployPage.copyLog')"
                              @click="copyTraceLog(trace, trace.script)"
                            >
                              <el-icon :size="12"><CopyDocument /></el-icon>
                            </button>
                          </div>
                          <pre v-if="trace.script" class="log-terminal-cmd">{{
                            trace.script.trim()
                          }}</pre>
                          <div class="log-terminal-out-wrap">
                            <span class="log-prompt">[goploy ~]#</span>
                            <el-button
                              v-if="
                                trace.state === 1 && !(trace.id in traceDetail)
                              "
                              type="primary"
                              link
                              size="small"
                              @click="getPublishTraceDetail(trace)"
                            >
                              {{ $t('deployPage.showDetail') }}
                            </el-button>
                            <pre
                              v-else-if="traceDetail[trace.id]"
                              class="log-terminal-output"
                              :class="{ 'is-error': trace.state === 0 }"
                              >{{ traceDetail[trace.id] }}</pre
                            >
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>

                  <div
                    v-else-if="Number(key) === PublishTraceType.Deploy"
                    class="step-card"
                  >
                    <div class="step-header">
                      <div class="step-header-left">
                        <span
                          class="step-badge"
                          :class="
                            isStageSuccess(traceList) ? 'is-success' : 'is-fail'
                          "
                        >
                          {{ isStageSuccess(traceList) ? '✓' : '✕' }}
                        </span>
                        <span class="step-title is-capitalize">
                          {{ projectRow.transferType }}
                        </span>
                        <span class="step-duration">
                          {{ getStageDuration(traceList) }}
                        </span>
                      </div>
                      <span class="step-time">
                        {{ traceList[traceList.length - 1].updateTime }}
                      </span>
                    </div>
                    <div class="step-body">
                      <div
                        v-for="(trace, traceKey) in traceList"
                        :key="trace.id || traceKey"
                        class="sub-step"
                      >
                        <div
                          v-loading="traceDetail[trace.id] === ''"
                          class="log-terminal"
                          :class="{ 'is-error': trace.state === 0 }"
                        >
                          <div class="log-terminal-bar">
                            <span>$ Command</span>
                            <button
                              type="button"
                              class="log-copy-btn"
                              :title="$t('deployPage.copyLog')"
                              @click="copyTraceLog(trace, trace.command)"
                            >
                              <el-icon :size="12"><CopyDocument /></el-icon>
                            </button>
                          </div>
                          <pre v-if="trace.command" class="log-terminal-cmd">{{
                            trace.command
                          }}</pre>
                          <div class="log-terminal-out-wrap">
                            <span class="log-prompt">[goploy ~]#</span>
                            <el-button
                              v-if="
                                trace.state === 1 && !(trace.id in traceDetail)
                              "
                              type="primary"
                              link
                              size="small"
                              @click="getPublishTraceDetail(trace)"
                            >
                              {{ $t('deployPage.showDetail') }}
                            </el-button>
                            <pre
                              v-else-if="traceDetail[trace.id]"
                              class="log-terminal-output"
                              :class="{ 'is-error': trace.state === 0 }"
                              >{{ traceDetail[trace.id] }}</pre
                            >
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>

                  <div
                    v-else-if="Number(key) === PublishTraceType.AfterDeploy"
                    class="step-card"
                  >
                    <div class="step-header">
                      <div class="step-header-left">
                        <span
                          class="step-badge"
                          :class="
                            isStageSuccess(traceList) ? 'is-success' : 'is-fail'
                          "
                        >
                          {{ isStageSuccess(traceList) ? '✓' : '✕' }}
                        </span>
                        <span class="step-title">{{
                          $t('deployPage.afterDeploy')
                        }}</span>
                        <span class="step-duration">
                          {{ getStageDuration(traceList) }}
                        </span>
                      </div>
                      <span class="step-time">
                        {{ traceList[traceList.length - 1].updateTime }}
                      </span>
                    </div>
                    <div class="step-body">
                      <div
                        v-for="(trace, traceKey) in traceList"
                        :key="trace.id || traceKey"
                        class="sub-step"
                      >
                        <div v-if="trace.step" class="sub-step-header">
                          <span class="sub-step-name">{{ trace.step }}</span>
                          <span class="step-time">{{ trace.updateTime }}</span>
                        </div>
                        <div
                          v-loading="traceDetail[trace.id] === ''"
                          class="log-terminal"
                          :class="{ 'is-error': trace.state === 0 }"
                        >
                          <div class="log-terminal-bar">
                            <span>$ Script</span>
                            <button
                              type="button"
                              class="log-copy-btn"
                              :title="$t('deployPage.copyLog')"
                              @click="copyTraceLog(trace, trace.script)"
                            >
                              <el-icon :size="12"><CopyDocument /></el-icon>
                            </button>
                          </div>
                          <pre v-if="trace.script" class="log-terminal-cmd">{{
                            trace.script.trim()
                          }}</pre>
                          <div class="log-terminal-out-wrap">
                            <span class="log-prompt">[goploy ~]#</span>
                            <el-button
                              v-if="
                                trace.state === 1 && !(trace.id in traceDetail)
                              "
                              type="primary"
                              link
                              size="small"
                              @click="getPublishTraceDetail(trace)"
                            >
                              {{ $t('deployPage.showDetail') }}
                            </el-button>
                            <pre
                              v-else-if="traceDetail[trace.id]"
                              class="log-terminal-output"
                              :class="{ 'is-error': trace.state === 0 }"
                              >{{ traceDetail[trace.id] }}</pre
                            >
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </el-tab-pane>
          </el-tabs>
        </div>

        <!-- Deploy Finish stage -->
        <div
          v-if="localTraceList[PublishTraceType.DeployFinish]"
          class="step-card"
        >
          <div class="step-header">
            <div class="step-header-left">
              <span
                class="step-badge"
                :class="
                  isStageSuccess(localTraceList[PublishTraceType.DeployFinish])
                    ? 'is-success'
                    : 'is-fail'
                "
              >
                {{
                  isStageSuccess(localTraceList[PublishTraceType.DeployFinish])
                    ? '✓'
                    : '✕'
                }}
              </span>
              <span class="step-title">{{
                $t('deployPage.deployFinish')
              }}</span>
              <span class="step-duration">
                {{
                  getStageDuration(
                    localTraceList[PublishTraceType.DeployFinish]
                  )
                }}
              </span>
            </div>
            <span class="step-time">
              {{
                localTraceList[PublishTraceType.DeployFinish][
                  localTraceList[PublishTraceType.DeployFinish].length - 1
                ].updateTime
              }}
            </span>
          </div>
          <div class="step-body">
            <div
              v-for="(trace, traceKey) in localTraceList[
                PublishTraceType.DeployFinish
              ]"
              :key="trace.id || traceKey"
              class="sub-step"
            >
              <div v-if="trace.step" class="sub-step-header">
                <span class="sub-step-name">{{ trace.step }}</span>
                <span class="step-time">{{ trace.updateTime }}</span>
              </div>
              <div
                v-loading="traceDetail[trace.id] === ''"
                class="log-terminal"
                :class="{ 'is-error': trace.state === 0 }"
              >
                <div class="log-terminal-bar">
                  <span>$ Script</span>
                  <button
                    type="button"
                    class="log-copy-btn"
                    :title="$t('deployPage.copyLog')"
                    @click="copyTraceLog(trace, trace.script)"
                  >
                    <el-icon :size="12"><CopyDocument /></el-icon>
                  </button>
                </div>
                <pre v-if="trace.script" class="log-terminal-cmd">{{
                  trace.script.trim()
                }}</pre>
                <div class="log-terminal-out-wrap">
                  <span class="log-prompt">[goploy ~]#</span>
                  <el-button
                    v-if="trace.state === 1 && !(trace.id in traceDetail)"
                    type="primary"
                    link
                    size="small"
                    @click="getPublishTraceDetail(trace)"
                  >
                    {{ $t('deployPage.showDetail') }}
                  </el-button>
                  <pre
                    v-else-if="traceDetail[trace.id]"
                    class="log-terminal-output"
                    :class="{ 'is-error': trace.state === 0 }"
                    >{{ traceDetail[trace.id] }}</pre
                  >
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </el-dialog>
</template>

<script lang="ts" setup>
import {
  Search,
  Refresh,
  Close,
  Loading,
  RefreshLeft,
  CopyDocument,
} from '@element-plus/icons-vue'
import RepoURL from '@/components/RepoURL/index.vue'
import {
  DeployState,
  DeployPreviewList,
  DeployRebuild,
  DeployTrace,
  DeployTraceDetail,
  PublishTraceType,
  PublishTraceData,
  PublishTraceExt,
} from '@/api/deploy'
import { ProjectData } from '@/api/project'
import { NamespaceUserOption } from '@/api/namespace'
import { copy, empty, parseTime, getTimeDiff } from '@/utils'
import { parseDiffLines } from './diff'
import type { ElDatePicker } from 'element-plus'
import { useI18n } from 'vue-i18n'
import dayjs from 'dayjs'
import { computed, onBeforeUnmount, watch, ref, reactive } from 'vue'
import { useAppStore } from '@/store/modules/app'

const appStore = useAppStore()
const dialogVisible = defineModel<boolean>({ default: false })
const props = withDefaults(
  defineProps<{
    showPreivew?: boolean
    projectRow: ProjectData
    onRebuilt?: () => void
  }>(),
  {
    showPreivew: true,
    onRebuilt: undefined,
  }
)
const { t } = useI18n()

const shortcuts = [
  {
    text: t('lastWeek'),
    onClick(picker: typeof ElDatePicker) {
      const end = new Date()
      const start = new Date()
      start.setTime(start.getTime() - 3600 * 1000 * 24 * 7)
      picker.emit('pick', [dayjs(start), dayjs(end)])
    },
  },
  {
    text: t('lastMonth'),
    onClick(picker: typeof ElDatePicker) {
      const end = new Date()
      const start = new Date()
      start.setTime(start.getTime() - 3600 * 1000 * 24 * 30)
      picker.emit('pick', [dayjs(start), dayjs(end)])
    },
  },
  {
    text: t('last3Months'),
    onClick(picker: typeof ElDatePicker) {
      const end = new Date()
      const start = new Date()
      start.setTime(start.getTime() - 3600 * 1000 * 24 * 90)
      picker.emit('pick', [dayjs(start), dayjs(end)])
    },
  },
]

const userOption = ref<NamespaceUserOption['datagram']['list']>([])
watch(dialogVisible, (val) => {
  if (val === true) {
    stopPolling()
    localTraceList.value = {}
    remoteTraceList.value = {}
    clearFilterParams()
    getPreviewList(props.projectRow.id)
    new NamespaceUserOption().request().then((response) => {
      userOption.value = response.data.list
    })
  }
})

const filterloading = ref(false)
const filterInpurtVisible = ref(false)
const filterParams = reactive<Record<string, any>>({
  userId: '',
  state: '',
  filename: '',
  branch: '',
  commit: '',
  commitDate: [],
  deployDate: [],
})
const gitTraceList = ref<(PublishTraceData & PublishTraceExt)[]>([])
const pagination = reactive({ page: 1, rows: 11, total: 0 })
const traceDetail = ref<Record<number, string>>({})
const publishToken = ref('')
const localTraceList = ref<
  Record<number, (PublishTraceData & PublishTraceExt)[]>
>({})
const remoteTraceList = ref<
  Record<string, Record<number, (PublishTraceData & PublishTraceExt)[]>>
>({})

const canRebuild = computed(
  () =>
    Boolean(props.onRebuilt) &&
    (['git', 'svn'].includes(props.projectRow.repoType) ||
      props.projectRow.symlinkPath !== '')
)

const hasAnyTrace = computed(
  () =>
    Object.keys(localTraceList.value).length > 0 ||
    Object.keys(remoteTraceList.value).length > 0
)

const filterlength = computed(() => {
  let number = 0
  for (const key in filterParams) {
    if (['projectId', 'loading', 'url'].indexOf(key) !== -1) {
      continue
    }
    if (!empty(filterParams[key])) {
      number++
    }
  }
  return number
})

function getEnvClass(env: number) {
  if (env === 1) return 'is-prod'
  if (env === 2) return 'is-pre'
  if (env === 3) return 'is-test'
  return 'is-dev'
}

function isTraceDeploying(item: PublishTraceData & PublishTraceExt) {
  return (
    item.token === props.projectRow.lastPublishToken &&
    props.projectRow.deployState === DeployState.Deploying
  )
}

function isTraceSuccess(item: PublishTraceData & PublishTraceExt) {
  if (
    item.token === props.projectRow.lastPublishToken &&
    props.projectRow.deployState === DeployState.Fail
  ) {
    return false
  }
  return item.state === 1
}

function getTraceCommitText(item: PublishTraceData & PublishTraceExt) {
  return ['ftp', 'sftp'].includes(props.projectRow.repoType)
    ? item.token
    : item.commit
}

function formatTraceCommit(item: PublishTraceData & PublishTraceExt) {
  const raw = getTraceCommitText(item)
  if (!raw) return item.token ? item.token.substring(0, 8) : '-'
  return raw.length > 10 ? raw.substring(0, 10) : raw
}

function formatShortTime(value: string) {
  if (!value) return ''
  return value.length >= 16 ? value.slice(5, 16) : value
}

function isStageSuccess(list: (PublishTraceData & PublishTraceExt)[]) {
  return !list.some((item) => item.state === 0)
}

function getStageDuration(list: (PublishTraceData & PublishTraceExt)[]) {
  if (!list.length) return '00:00'
  return getTimeDiff(list[list.length - 1].updateTime, list[0].insertTime)
}

function isServerSuccess(
  stages: Record<number, (PublishTraceData & PublishTraceExt)[]>
) {
  return Object.values(stages).every((list) => isStageSuccess(list))
}

function copyText(text: string) {
  if (!text) return
  copy(text)
  ElMessage.success(t('deployPage.copied'))
}

function copyTraceLog(trace: PublishTraceData & PublishTraceExt, cmd?: string) {
  const parts: string[] = []
  if (cmd) parts.push(cmd.trim())
  const detail = traceDetail.value[trace.id]
  if (detail) parts.push(detail)
  copyText(parts.join('\n'))
}

const clearFilterParams = () => {
  filterParams.userId = ''
  filterParams.state = ''
  filterParams.filename = ''
  filterParams.branch = ''
  filterParams.commit = ''
  filterParams.commitDate = []
  filterParams.deployDate = []
}

const getPreviewList = (projectId: number) => {
  filterloading.value = true
  traceDetail.value = {}
  new DeployPreviewList(
    {
      projectId: projectId,
      commitDate: filterParams.commitDate
        ? filterParams.commitDate
            .map((date: string) => dayjs(date).format('YYYY-MM-DD HH:mm:ss'))
            .join(',')
        : '',
      deployDate: filterParams.deployDate
        ? filterParams.deployDate
            .map((date: string) => dayjs(date).format('YYYY-MM-DD HH:mm:ss'))
            .join(',')
        : '',
      branch: filterParams.branch,
      commit: filterParams.commit,
      filename: filterParams.filename,
      userId: filterParams.userId !== '' ? Number(filterParams.userId) : 0,
      state: filterParams.state === '' ? -1 : Number(filterParams.state),
      token:
        props.showPreivew === false ? props.projectRow.lastPublishToken : '',
    },
    pagination
  )
    .request()
    .then((response) => {
      gitTraceList.value = response.data.list.map((item) => {
        const element = item as PublishTraceData & PublishTraceExt
        element.commit = element.ext.replaceAll('"', '')
        return element
      })
      if (gitTraceList.value.length > 0) {
        publishToken.value = gitTraceList.value[0].token
        getPublishTrace(publishToken.value)
      } else {
        localTraceList.value = {}
        remoteTraceList.value = {}
      }
      pagination.total = response.data.pagination.total
    })
    .finally(() => {
      filterloading.value = false
    })
}

const searchPreviewList = () => {
  filterInpurtVisible.value = false
  handlePageChange(1)
}

const handlePageChange = (page: number) => {
  pagination.page = page
  getPreviewList(props.projectRow.id)
}

const traceLoading = ref(false)
const activeRomoteTracePane = ref('')
let timeout: ReturnType<typeof setInterval> | undefined

function stopPolling() {
  if (timeout !== undefined) {
    clearInterval(timeout)
    timeout = undefined
  }
}

onBeforeUnmount(() => {
  stopPolling()
})

function selectTrace(token: string) {
  if (publishToken.value === token) return
  publishToken.value = token
  getPublishTrace(token)
}

function getPublishTrace(token: string) {
  traceLoading.value = timeout === undefined
  new DeployTrace({ lastPublishToken: token })
    .request()
    .then((response) => {
      const publishTraceList = response.data.list.map((element) => {
        if (element.ext !== '') {
          Object.assign(element, JSON.parse(element.ext))
        }
        return element as PublishTraceData & PublishTraceExt
      })
      localTraceList.value = {}
      remoteTraceList.value = {}
      for (const trace of publishTraceList) {
        if (trace.detail !== '') {
          traceDetail.value[trace.id] = trace.detail
        }
        if (
          [
            PublishTraceType.Queue,
            PublishTraceType.BeforePull,
            PublishTraceType.Pull,
            PublishTraceType.AfterPull,
            PublishTraceType.DeployFinish,
          ].includes(trace.type)
        ) {
          if (!localTraceList.value[trace.type]) {
            localTraceList.value[trace.type] = []
          }
          localTraceList.value[trace.type].push(trace)
        } else if (
          [
            PublishTraceType.BeforeDeploy,
            PublishTraceType.Deploy,
            PublishTraceType.AfterDeploy,
          ].includes(trace.type)
        ) {
          if (!remoteTraceList.value[trace.serverName]) {
            remoteTraceList.value[trace.serverName] = {}
          }
          if (!remoteTraceList.value[trace.serverName][trace.type]) {
            remoteTraceList.value[trace.serverName][trace.type] = []
          }

          remoteTraceList.value[trace.serverName][trace.type].push(trace)
        }
      }
      const servers = Object.keys(remoteTraceList.value)
      if (!servers.includes(activeRomoteTracePane.value)) {
        activeRomoteTracePane.value = servers[0] || ''
      }
      if (props.projectRow.lastPublishToken === token) {
        if (
          props.projectRow.deployState === DeployState.Deploying &&
          timeout === undefined
        ) {
          timeout = setInterval(() => {
            getPublishTrace(token)
          }, 1000)
        } else if (props.projectRow.deployState !== DeployState.Deploying) {
          stopPolling()
        }
      } else {
        stopPolling()
      }
    })
    .finally(() => {
      traceLoading.value = false
    })
}

const onClose = () => {
  filterInpurtVisible.value = false
  stopPolling()
}

const getPublishTraceDetail = (data: PublishTraceData) => {
  traceDetail.value[data.id] = ''
  new DeployTraceDetail({ id: data.id }).request().then((response) => {
    traceDetail.value[data.id] =
      response.data.detail === ''
        ? t('deployPage.noDetail')
        : response.data.detail
  })
}

const rebuild = (data: PublishTraceData & PublishTraceExt) => {
  ElMessageBox.confirm(
    t('deployPage.publishCommitTips', {
      commit: data.commit || data.token,
    }),
    t('tips'),
    {
      confirmButtonText: t('confirm'),
      cancelButtonText: t('cancel'),
      type: 'warning',
    }
  )
    .then(() => {
      filterloading.value = true
      new DeployRebuild({ projectId: props.projectRow.id, token: data.token })
        .request()
        .then((response) => {
          if (response.data.type === 'symlink') {
            ElMessage.success(t('success'))
          } else {
            props.onRebuilt?.()
          }
          dialogVisible.value = false
        })
        .finally(() => {
          filterloading.value = false
        })
    })
    .catch(() => {})
}
</script>

<style lang="scss" scoped>
@use '@/styles/mixin.scss' as *;

.dialog-header {
  display: flex;
  align-items: center;
  gap: 8px;
  &-title {
    font-size: 16px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }
  &-sep {
    color: var(--el-text-color-placeholder);
  }
  &-project {
    font-size: 15px;
    font-weight: 600;
    color: var(--el-text-color-regular);
  }
}

.env-badge {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 20px;
  padding: 0 8px;
  border-radius: var(--radius-pill);
  font-size: 11px;
  font-weight: 500;
  color: var(--el-text-color-regular);
  background-color: var(--el-fill-color);
  &::before {
    content: '';
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background-color: var(--el-border-color-darker);
  }
  &.is-prod::before {
    background-color: var(--el-color-danger);
  }
  &.is-pre::before {
    background-color: var(--el-color-warning);
  }
  &.is-test::before {
    background-color: var(--el-color-primary);
  }
}

.detail-layout {
  display: flex;
  gap: 16px;
  height: 560px;
  &.is-mobile {
    flex-direction: column;
    height: auto;
    .publish-preview {
      width: 100%;
      padding-right: 0;
      border-right: none;
      border-bottom: 1px solid var(--el-border-color-lighter);
      padding-bottom: 12px;
    }
  }
}

.publish-preview {
  display: flex;
  flex-direction: column;
  width: 300px;
  flex-shrink: 0;
  padding-right: 16px;
  border-right: 1px solid var(--el-border-color-lighter);
}

.preview-toolbar {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 10px;
}

.filter-popover-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.filter-popover-title {
  font-size: 14px;
  font-weight: 600;
}

.filter-row {
  display: flex;
  align-items: center;
  margin-top: 6px;
}

.publish-filter-label {
  width: 76px;
  font-size: 12px;
  flex-shrink: 0;
}

.filter-popover-footer {
  display: flex;
  justify-content: flex-end;
  gap: 6px;
  margin-top: 12px;
}

.history-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding-right: 2px;
  @include scrollBar();
}

.history-item {
  padding: 8px 10px;
  border-radius: var(--radius-lg);
  border: 1px solid var(--el-border-color-lighter);
  background-color: var(--el-bg-color);
  cursor: pointer;
  transition: background-color 0.15s, border-color 0.15s;
  &:hover {
    background-color: var(--el-fill-color-light);
    border-color: var(--el-border-color);
    .history-rebuild-btn {
      opacity: 1;
    }
  }
  &.is-selected {
    background-color: var(--el-color-primary-light-9);
    border-color: var(--el-color-primary-light-5);
    .history-rebuild-btn {
      opacity: 1;
    }
  }
  &-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }
  &-main {
    display: flex;
    align-items: center;
    gap: 7px;
    min-width: 0;
  }
  &-right {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-shrink: 0;
  }
  &-bottom {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    margin-top: 4px;
    padding-left: 14px;
    font-size: 11px;
    color: var(--el-text-color-secondary);
  }
}

.history-status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
  &.is-success {
    background-color: var(--el-color-success);
  }
  &.is-fail {
    background-color: var(--el-color-danger);
  }
}

.history-status-icon {
  font-size: 13px;
  color: var(--el-color-warning);
  flex-shrink: 0;
}

.history-commit {
  font-family: Consolas, Menlo, Monaco, monospace;
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.history-duration {
  font-family: Consolas, Menlo, Monaco, monospace;
  font-size: 11px;
  color: var(--el-text-color-secondary);
}

.history-rebuild-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  padding: 0;
  border: none;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--el-text-color-secondary);
  cursor: pointer;
  opacity: 0;
  transition: opacity 0.15s, background-color 0.15s, color 0.15s;
  &:hover {
    background-color: var(--el-color-danger-light-9);
    color: var(--el-color-danger);
  }
}

.history-publisher {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.history-time {
  font-family: Consolas, Menlo, Monaco, monospace;
  flex-shrink: 0;
}

.preview-pagination {
  display: flex;
  justify-content: flex-end;
  padding-top: 8px;
  border-top: 1px solid var(--el-border-color-extra-light);
  margin-top: 8px;
}

.project-detail {
  flex: 1;
  min-width: 0;
  height: 100%;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding-right: 4px;
  @include scrollBar();
}

.step-card {
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--radius-lg);
  background-color: var(--el-bg-color);
  overflow: hidden;
  flex-shrink: 0;
}

.step-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 9px 14px;
  background-color: var(--el-fill-color-lighter);
  border-bottom: 1px solid var(--el-border-color-extra-light);
  &-left {
    display: flex;
    align-items: center;
    gap: 8px;
  }
}

.step-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  font-size: 11px;
  font-weight: 700;
  flex-shrink: 0;
  &.is-success {
    color: var(--el-color-success);
    background-color: var(--el-color-success-light-9);
  }
  &.is-fail {
    color: var(--el-color-danger);
    background-color: var(--el-color-danger-light-9);
  }
}

.step-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  &.is-capitalize {
    text-transform: capitalize;
  }
}

.step-duration {
  font-family: Consolas, Menlo, Monaco, monospace;
  font-size: 11px;
  padding: 1px 6px;
  border-radius: var(--radius-pill);
  background-color: var(--el-fill-color);
  color: var(--el-text-color-secondary);
}

.step-time {
  font-family: Consolas, Menlo, Monaco, monospace;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.step-body {
  padding: 12px 14px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.git-meta-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px 16px;
}

.git-meta-item {
  display: flex;
  align-items: baseline;
  gap: 8px;
  min-width: 0;
  font-size: 13px;
  &.is-full {
    grid-column: 1 / -1;
  }
}

.git-meta-label {
  width: 56px;
  flex-shrink: 0;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.git-meta-value {
  color: var(--el-text-color-primary);
  word-break: break-all;
  &.is-mono {
    font-family: Consolas, Menlo, Monaco, monospace;
    font-size: 12px;
  }
  &.is-nowrap {
    white-space: nowrap;
    word-break: normal;
  }
}

.sub-step {
  display: flex;
  flex-direction: column;
  gap: 6px;
  &-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 12px;
  }
  &-name {
    font-weight: 600;
    color: var(--el-text-color-regular);
  }
}

.log-terminal {
  border-radius: var(--radius-md);
  overflow: hidden;
  background-color: #121921;
  border: 1px solid #243240;
  font-family: 'JetBrains Mono', 'Cascadia Mono', Consolas, Menlo, Monaco,
    monospace;
  font-size: 12px;
  line-height: 1.55;
  color: #dce4ee;
  &.is-error {
    border-color: rgba(245, 108, 108, 0.45);
  }
  &-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 5px 10px;
    background-color: #0d1218;
    border-bottom: 1px solid #1e2a36;
    font-size: 11px;
    color: #8c99a6;
  }
  &-cmd {
    margin: 0;
    padding: 8px 12px;
    color: #79bbff;
    white-space: pre-wrap;
    word-break: break-all;
    border-bottom: 1px dashed #243240;
  }
  > .log-terminal-output {
    margin: 0;
    padding: 8px 12px;
  }
  &-out-wrap {
    padding: 8px 12px;
  }
  &-output {
    margin: 4px 0 0;
    padding: 0;
    color: #dce4ee;
    white-space: pre-wrap;
    word-break: break-all;
    &.is-error {
      color: #f87171;
    }
  }
}

.log-prompt {
  color: #67c23a;
  margin-right: 8px;
  user-select: none;
}

.diff-add {
  color: #4ade80;
}

.diff-del {
  color: #f87171;
}

.diff-hunk {
  color: #79bbff;
}

.log-copy-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  padding: 0;
  border: none;
  border-radius: var(--radius-sm);
  background: transparent;
  color: #8c99a6;
  cursor: pointer;
  &:hover {
    background-color: rgba(255, 255, 255, 0.1);
    color: #f0f4f8;
  }
}

.remote-tabs-wrap {
  flex-shrink: 0;
}

.remote-tabs {
  :deep(.el-tabs__header) {
    margin-bottom: 10px;
  }
}

.server-tab-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.server-tab-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  &.is-success {
    background-color: var(--el-color-success);
  }
  &.is-fail {
    background-color: var(--el-color-danger);
  }
}

.server-stage-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
</style>
