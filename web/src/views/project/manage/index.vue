<template>
  <el-row class="app-container">
    <el-row class="app-bar" justify="space-between">
      <el-row>
        <el-input
          v-model="searchProject.projectName"
          style="width: 200px"
          :placeholder="$t('filterProjectName')"
        />
        <el-select
          v-model="searchProject.label"
          :max-collapse-tags="1"
          style="width: 300px"
          multiple
          clearable
          collapse-tags
          collapse-tags-tooltip
          :placeholder="$t('projectPage.filterProjectLabel')"
        >
          <el-option
            v-for="item in labelList"
            :key="item"
            :label="item"
            :value="item"
          />
        </el-select>
      </el-row>

      <el-row>
        <el-button
          :loading="tableLoading"
          :title="$t('serverPage.refresh')"
          :icon="Refresh"
          @click="refresList"
        />
        <Button
          type="primary"
          :icon="Plus"
          :tooltip="$t('add')"
          :permissions="[pms.AddProject]"
          @click="handleAdd"
        />
      </el-row>
    </el-row>
    <el-row class="app-table">
      <el-table
        v-loading="tableLoading"
        highlight-current-row
        height="100%"
        :data="tablePage.list"
      >
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="name" :label="$t('name')" width="180">
          <template #default="scope">
            <el-link
              v-if="isLink(scope.row.name)"
              :href="scope.row.name"
              type="primary"
              target="_blank"
            >
              {{ scope.row.name }}
              <el-icon>
                <Link />
              </el-icon>
            </el-link>
            <span v-else>{{ scope.row.name }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="$t('projectURL')" min-width="330">
          <template #default="scope">
            <RepoURL :url="scope.row.url" :text="hideURLPwd(scope.row.url)">
            </RepoURL>
          </template>
        </el-table-column>
        <el-table-column
          prop="path"
          :label="$t('projectPath')"
          min-width="200"
        />
        <el-table-column width="120" :label="$t('environment')" align="center">
          <template #default="scope">
            {{ $t(`envOption[${scope.row.environment || 0}]`) }}
          </template>
        </el-table-column>
        <el-table-column
          prop="branch"
          width="160"
          :label="$t('branch')"
          align="center"
        />
        <el-table-column width="80" :label="$t('review')" align="center">
          <template #default="scope">
            <span v-if="scope.row.review === 0">{{ $t('close') }}</span>
            <span v-else>{{ $t('open') }}</span>
          </template>
        </el-table-column>
        <el-table-column
          width="110"
          align="center"
          :label="$t('autoDeploy')"
          :fixed="appStore.isMobile ? false : 'right'"
        >
          <template #default="scope">
            <span v-if="scope.row.autoDeploy === 0">{{ $t('close') }}</span>
            <span v-else>{{ $t('open') }}</span>
            <Button
              type="primary"
              link
              :icon="Edit"
              :permissions="[pms.SwitchProjectWebhook]"
              @click="handleAutoDeploy(scope.row)"
            />
          </template>
        </el-table-column>
        <el-table-column
          prop="operation"
          :label="$t('op')"
          width="250"
          align="center"
          :fixed="appStore.isMobile ? false : 'right'"
        >
          <template #default="scope">
            <Button
              type="primary"
              :icon="Edit"
              :tooltip="$t('edit')"
              :permissions="[pms.EditProject]"
              @click="handleEdit(scope.row)"
            />
            <Button
              type="info"
              :icon="Files"
              :tooltip="$t('file')"
              :permissions="[pms.ManageRepository]"
              @click="handleShowFiles(scope.row)"
            />
            <Button
              type="info"
              :icon="DocumentCopy"
              :tooltip="$t('copy')"
              :permissions="[pms.AddProject]"
              @click="handleCopy(scope.row)"
            />
            <Button
              type="danger"
              :icon="Delete"
              :tooltip="$t('delete')"
              :permissions="[pms.DeleteProject]"
              @click="handleRemove(scope.row)"
            />
          </template>
        </el-table-column>
      </el-table>
    </el-row>
    <el-row justify="end" class="app-page">
      <el-pagination
        :total="tablePage.total"
        :page-size="pagination.rows"
        background
        layout="total, prev, pager, next"
        @current-change="handlePageChange"
      />
    </el-row>
    <el-dialog
      v-model="dialogVisible"
      :title="$t('setting')"
      width="60%"
      class="project-setting-dialog"
      :fullscreen="appStore.isMobile"
      :close-on-click-modal="false"
    >
      <el-form
        ref="form"
        v-loading="formProps.disabled"
        :model="formData"
        label-width="120px"
        :label-position="appStore.isMobile ? 'top' : 'right'"
        @submit.prevent
      >
        <el-tabs v-model="formProps.tab">
          <el-tab-pane name="base">
            <template #label>
              <span style="vertical-align: middle">
                {{ $t('baseSetting') }}
              </span>
            </template>
            <el-form-item
              :label="$t('name')"
              prop="name"
              :rules="[
                {
                  required: true,
                  message: $t('requiredTips', { field: $t('name') }),
                  trigger: ['blur'],
                },
              ]"
            >
              <el-input
                v-model.trim="formData.name"
                autocomplete="off"
                placeholder="goploy"
              />
            </el-form-item>

            <el-form-item
              prop="url"
              :rules="[
                {
                  required: formData.repoType !== 'empty',
                  message: $t('requiredTips', {
                    field: $t('projectPage.repositoryUrl'),
                  }),
                  trigger: ['blur'],
                },
              ]"
            >
              <template #label>
                <span style="vertical-align: middle; padding-right: 4px">
                  {{ $t('projectURL') }}
                </span>
                <el-tooltip placement="top">
                  <template #content>
                    ssh://[username:password@]host.xz[:port]/path/to/repo.git/<br />
                    git@host.xz[:port]/path/to/repo.git/<br />
                    http[s]://[username:password@]host.xz[:port]/path/to/repo.git/<br />
                    svn://host.xz[:port]/path --username= --password=<br />
                    ftp[s]://[username:password@]host.xz[:port]/path/to/repo<br />
                    sftp://host.xz[:port]/path/to/repo --user= --keyFile=
                  </template>
                  <el-icon>
                    <question-filled />
                  </el-icon>
                </el-tooltip>
              </template>
              <el-row style="width: 100%">
                <el-select v-model="formData.repoType" style="width: 120px">
                  <el-option label="git" value="git" />
                  <el-option label="svn" value="svn" />
                  <el-option label="ftp" value="ftp" />
                  <el-option label="sftp" value="sftp" />
                  <el-option label="empty" value="empty" />
                </el-select>
                <el-input
                  v-model.trim="formData.url"
                  style="flex: 1"
                  autocomplete="off"
                  :placeholder="$t('projectPage.repositoryUrl')"
                  @change="formProps.branch = []"
                />
                <el-button
                  :icon="View"
                  type="success"
                  :loading="formProps.pinging"
                  @click="pingRepos"
                >
                  {{ $t('projectPage.testConnection') }}
                </el-button>
              </el-row>
            </el-form-item>
            <el-form-item
              :label="$t('projectPath')"
              prop="path"
              :rules="[
                {
                  required: true,
                  message: $t('requiredTips', { field: $t('projectPath') }),
                  trigger: ['blur'],
                },
              ]"
            >
              <el-input
                v-model.trim="formData.path"
                autocomplete="off"
                placeholder="/var/www/goploy"
                @input="() => handleSymlink(formProps.symlink)"
              />
            </el-form-item>
            <el-form-item
              :label="$t('environment')"
              prop="environment"
              :rules="[
                {
                  required: true,
                  message: $t('requiredTips', { field: $t('environment') }),
                  trigger: ['blur'],
                },
              ]"
            >
              <el-select v-model="formData.environment" style="width: 100%">
                <el-option :label="$t('envOption[1]')" :value="1" />
                <el-option :label="$t('envOption[2]')" :value="2" />
                <el-option :label="$t('envOption[3]')" :value="3" />
                <el-option :label="$t('envOption[4]')" :value="4" />
              </el-select>
            </el-form-item>
            <el-form-item
              :label="$t('branch')"
              prop="branch"
              :rules="[
                {
                  required: true,
                  message: $t('requiredTips', { field: $t('branch') }),
                  trigger: ['blur'],
                },
              ]"
            >
              <el-row style="width: 100%">
                <el-select
                  v-model="formData.branch"
                  filterable
                  allow-create
                  default-first-option
                  style="flex: 1"
                >
                  <el-option
                    v-for="branch in formProps.branch"
                    :key="branch"
                    :label="branch"
                    :value="branch"
                  />
                </el-select>
                <el-button
                  :icon="Search"
                  type="success"
                  :loading="formProps.lsBranchLoading"
                  @click="getRemoteBranchList"
                >
                  {{ $t('projectPage.lishBranch') }}
                </el-button>
              </el-row>
            </el-form-item>
            <el-form-item
              :label="$t('projectPage.transferType')"
              prop="transferType"
            >
              <el-radio-group v-model="formData.transferType">
                <el-radio value="rsync">
                  rsync
                  <el-link
                    underline="never"
                    :href="$t('projectPage.rsyncDoc')"
                    target="_blank"
                    :icon="QuestionFilled"
                    style="color: #666"
                  />
                </el-radio>
                <el-radio value="sftp">
                  sftp
                  <el-link
                    underline="never"
                    :href="$t('projectPage.sftpDoc')"
                    target="_blank"
                    :icon="QuestionFilled"
                    style="color: #666"
                  />
                </el-radio>
                <el-radio value="custom">
                  custom
                  <el-link
                    underline="never"
                    :href="$t('projectPage.customDoc')"
                    target="_blank"
                    :icon="QuestionFilled"
                    style="color: #666"
                  />
                </el-radio>
              </el-radio-group>
            </el-form-item>
            <el-form-item
              :label="$t('projectPage.transferOption')"
              prop="transferOption"
            >
              <el-input
                v-model="formData.transferOption"
                type="textarea"
                :rows="3"
                autocomplete="off"
                placeholder="-rtv --exclude .git --delete-after"
              />
            </el-form-item>
            <el-form-item prop="notifyTarget" :rules="notifyTargetRules">
              <template #label>
                <el-link
                  type="primary"
                  href="https://docs.goploy.cn/#/dependency/notice"
                  target="_blank"
                >
                  {{ $t('projectPage.deployNotice') }}
                </el-link>
              </template>
              <el-row style="width: 100%">
                <el-select v-model="formData.notifyType" clearable>
                  <el-option :label="$t('webhookOption[0]')" :value="0" />
                  <el-option :label="$t('webhookOption[1]')" :value="1" />
                  <el-option :label="$t('webhookOption[2]')" :value="2" />
                  <el-option :label="$t('webhookOption[3]')" :value="3" />
                  <el-option :label="$t('webhookOption[255]')" :value="255" />
                </el-select>
                <el-input
                  v-if="formData.notifyType > 0"
                  v-model.trim="formData.notifyTarget"
                  style="flex: 1"
                  autocomplete="off"
                  placeholder="webhook"
                />
              </el-row>
            </el-form-item>
            <el-form-item :label="$t('server')" prop="serverIds">
              <el-radio-group
                v-model="formData.deployServerMode"
                style="margin-bottom: 5px"
              >
                <el-radio value="parallel">{{ $t('parallel') }}</el-radio>
                <el-radio value="serial">{{ $t('serial') }}</el-radio>
              </el-radio-group>
              <el-select
                v-model="formData.serverIds"
                multiple
                filterable
                style="width: 100%"
              >
                <el-option
                  v-for="(item, index) in serverOption"
                  :key="index"
                  :label="item.label"
                  :value="item.id"
                />
              </el-select>
            </el-form-item>
            <el-form-item :label="$t('user')" prop="userIds">
              <el-select
                v-model="formData.userIds"
                multiple
                filterable
                style="width: 100%"
              >
                <el-option
                  v-for="(item, index) in userOption.filter(
                    (item) => item.roleId > 0
                  )"
                  :key="index"
                  :label="item.userName"
                  :value="item.userId"
                />
              </el-select>
            </el-form-item>
            <el-form-item :label="$t('tag')" prop="tag">
              <el-select
                v-model="formProps.label"
                style="width: 100%"
                :max-collapse-tags="5"
                allow-create
                :reserve-keyword="false"
                collapse-tags-tooltip
                multiple
                clearable
                filterable
                default-first-option
              >
                <el-option
                  v-for="item in labelList"
                  :key="item"
                  :label="item"
                  :value="item"
                />
              </el-select>
            </el-form-item>
          </el-tab-pane>
          <el-tab-pane name="review">
            <template #label>
              <span style="vertical-align: middle">
                {{ $t('projectPage.publishReview') }}
              </span>
            </template>
            <el-form-item label="" label-width="10px">
              <el-radio-group v-model="formData.review">
                <el-radio :value="0">{{ $t('close') }}</el-radio>
                <el-radio :value="1">{{ $t('open') }}</el-radio>
              </el-radio-group>
            </el-form-item>
            <el-form-item
              v-show="formData.review"
              :label="$t('projectPage.url')"
              label-width="60px"
            >
              <el-input
                v-model.trim="formProps.reviewURL"
                autocomplete="off"
                placeholder="http(s)://domain?custom-param=1"
              />
            </el-form-item>
            <el-form-item
              v-show="formData.review"
              :label="$t('param')"
              label-width="60px"
            >
              <el-checkbox-group v-model="formProps.reviewURLParam">
                <el-checkbox
                  v-for="(item, key) in formProps.reviewURLParamOption"
                  :key="key"
                  :value="item.value"
                  :disabled="item['disabled']"
                >
                  {{ item.label }}
                </el-checkbox>
              </el-checkbox-group>
            </el-form-item>
            <el-row
              v-show="formData.review"
              style="margin: 0 10px; white-space: pre-wrap"
            >
              {{ $t('projectPage.reviewFooterTips') }}
            </el-row>
          </el-tab-pane>
          <el-tab-pane name="symlink">
            <template #label>
              <span style="vertical-align: middle">
                {{ $t('projectPage.symlinkLabel') }}
              </span>
            </template>
            <el-row style="margin: 0 10px 18px; white-space: pre-line">
              {{ $t('projectPage.symlinkHeaderTips') }}
            </el-row>
            <el-form-item
              :label="$t('projectPage.symlink')"
              label-width="120px"
            >
              <el-radio-group
                v-model="formProps.symlink"
                @change="handleSymlink"
              >
                <el-radio :value="false">{{ $t('close') }}</el-radio>
                <el-radio :value="true">
                  {{ $t('open') }}
                </el-radio>
              </el-radio-group>
            </el-form-item>
            <el-form-item
              v-show="formProps.symlink"
              :label="$t('projectPage.backupNumber')"
              label-width="120px"
            >
              <el-input-number
                v-model="formData.symlinkBackupNumber"
                :min="1"
              />
            </el-form-item>
            <el-form-item
              v-show="formProps.symlink"
              :label="$t('directory')"
              prop="symlink_path"
              label-width="120px"
            >
              <el-input v-model="formData.symlinkPath" readonly disabled>
                <template #append>/uuid-version</template>
              </el-input>
              <div class="el-form-item__error">
                (path =
                project.path.dirname/goploy-symlink/project.path.basename/uuid-version)
              </div>
            </el-form-item>
            <el-row
              v-show="formProps.symlink"
              style="margin: 5px 10px 0; white-space: pre-line"
            >
              {{ $t('projectPage.symlinkFooterTips') }}
            </el-row>
          </el-tab-pane>
          <el-tab-pane name="afterPullScript">
            <template #label>
              <span class="tab-label-with-help">
                <span>{{ $t('projectPage.afterPullScriptLabel') }}</span>
                <el-tooltip class="item" effect="dark" placement="bottom">
                  <template #content>
                    <div style="white-space: pre-line">
                      {{ $t('projectPage.afterPullScriptTips') }}
                    </div>
                  </template>
                  <el-icon class="tab-help-icon" :size="14">
                    <question-filled />
                  </el-icon>
                </el-tooltip>
              </span>
            </template>
            <el-form-item prop="afterPullScript" label-width="0px">
              <CodeEditor
                v-model="formData.script.afterPull.content"
                v-model:mode="formData.script.afterPull.mode"
                :lang="scriptLang.getScriptLang(formData.script.afterPull.mode)"
                :mode-options="scriptLang.Option"
                :mode-placeholder="
                  $t('projectPage.scriptMode') + '(Default: bash)'
                "
                :variables="afterPullVariables"
                :placeholder="$t('projectPage.switchedToProjectDir')"
                :new-line-mode="
                  formData.script.afterPull.mode === 'cmd' ? 'windows' : 'unix'
                "
                @mode-change="
                  (mode: string) =>
                    handleScriptModeChange(ScriptKey.AfterPull, mode)
                "
              />
            </el-form-item>
          </el-tab-pane>
          <el-tab-pane name="afterDeployScript">
            <template #label>
              <span class="tab-label-with-help">
                <span>{{ $t('projectPage.afterDeployScriptLabel') }}</span>
                <el-tooltip class="item" effect="dark" placement="bottom">
                  <template #content>
                    <div style="white-space: pre-line">
                      {{ $t('projectPage.afterDeployScriptTips') }}
                    </div>
                  </template>
                  <el-icon class="tab-help-icon" :size="14">
                    <question-filled />
                  </el-icon>
                </el-tooltip>
              </span>
            </template>
            <el-form-item prop="afterDeployScript" label-width="0px">
              <CodeEditor
                v-model="formData.script.afterDeploy.content"
                v-model:mode="formData.script.afterDeploy.mode"
                :lang="
                  scriptLang.getScriptLang(formData.script.afterDeploy.mode)
                "
                :mode-options="scriptLang.Option"
                :mode-placeholder="
                  $t('projectPage.scriptMode') + '(Default: bash)'
                "
                :variables="afterDeployVariables"
                :new-line-mode="
                  formData.script.afterDeploy.mode === 'cmd'
                    ? 'windows'
                    : 'unix'
                "
                @mode-change="
                  (mode: string) =>
                    handleScriptModeChange(ScriptKey.AfterDeploy, mode)
                "
              />
            </el-form-item>
          </el-tab-pane>
          <el-tab-pane name="deployFinishScript">
            <template #label>
              <span class="tab-label-with-help">
                <span>{{ $t('projectPage.deployFinishScriptLabel') }}</span>
                <el-tooltip class="item" effect="dark" placement="bottom">
                  <template #content>
                    <div style="white-space: pre-line">
                      {{ $t('projectPage.deployFinishScriptTips') }}
                    </div>
                  </template>
                  <el-icon class="tab-help-icon" :size="14">
                    <question-filled />
                  </el-icon>
                </el-tooltip>
              </span>
            </template>
            <el-form-item prop="deployFinishScript" label-width="0px">
              <CodeEditor
                v-model="formData.script.deployFinish.content"
                v-model:mode="formData.script.deployFinish.mode"
                :lang="
                  scriptLang.getScriptLang(formData.script.deployFinish.mode)
                "
                :mode-options="scriptLang.Option"
                :mode-placeholder="
                  $t('projectPage.scriptMode') + '(Default: bash)'
                "
                :variables="afterPullVariables"
                :placeholder="$t('projectPage.switchedToProjectDir')"
                :new-line-mode="
                  formData.script.deployFinish.mode === 'cmd'
                    ? 'windows'
                    : 'unix'
                "
                @mode-change="
                  (mode: string) =>
                    handleScriptModeChange(ScriptKey.DeployFinish, mode)
                "
              />
            </el-form-item>
          </el-tab-pane>
          <el-tab-pane name="customVariable">
            <template #label>
              <span class="tab-label-with-help">
                <span>{{ $t('projectPage.customVariableLabel') }}</span>
                <el-tooltip class="item" effect="dark" placement="bottom">
                  <template #content>
                    <div style="white-space: pre-line">
                      {{ $t('projectPage.customVariableTips') }}
                    </div>
                  </template>
                  <el-icon class="tab-help-icon" :size="14">
                    <question-filled />
                  </el-icon>
                </el-tooltip>
              </span>
            </template>
            <div class="custom-var-editor">
              <div
                v-if="!formData.script.customVariables?.length"
                class="custom-var-empty"
              >
                <div class="custom-var-empty-badge">${}</div>
                <div class="custom-var-empty-desc">
                  {{ $t('projectPage.customVariableEmptyTips') }}
                </div>
                <el-button
                  type="primary"
                  plain
                  :icon="Plus"
                  @click="handleCustomVariableAdd"
                >
                  {{ $t('projectPage.addVariable') }}
                </el-button>
              </div>
              <template v-else>
                <div class="custom-var-grid is-header">
                  <span>{{ $t('projectPage.variableName') }}</span>
                  <span>{{ $t('type') }}</span>
                  <span>{{ $t('projectPage.variableValueCol') }}</span>
                  <span />
                </div>
                <div class="custom-var-list">
                  <div
                    v-for="(variable, index) in formData.script.customVariables"
                    :key="index"
                    class="custom-var-item"
                  >
                    <div class="custom-var-grid is-row">
                      <el-input
                        :ref="(el) => setCustomVarNameInputRef(index, el)"
                        v-model.trim="variable.name"
                        class="custom-var-name-input"
                        :class="{
                          'is-duplicate': isDuplicateVariableName(
                            variable.name
                          ),
                        }"
                        autocomplete="off"
                        :placeholder="$t('projectPage.variableNamePlaceholder')"
                      >
                        <template #prepend>${</template>
                        <template #append>}</template>
                      </el-input>

                      <div class="var-type-switch" role="radiogroup">
                        <button
                          type="button"
                          class="var-type-switch-btn"
                          :class="{ 'is-active': variable.type !== 'list' }"
                          @click="variable.type = 'string'"
                        >
                          {{ $t('projectPage.variableTypeString') }}
                        </button>
                        <button
                          type="button"
                          class="var-type-switch-btn"
                          :class="{ 'is-active': variable.type === 'list' }"
                          @click="variable.type = 'list'"
                        >
                          {{ $t('projectPage.variableTypeList') }}
                        </button>
                      </div>

                      <el-select
                        v-if="variable.type === 'list'"
                        :model-value="parseVariableList(variable.value)"
                        class="custom-var-list-select"
                        multiple
                        filterable
                        allow-create
                        default-first-option
                        :reserve-keyword="false"
                        :no-data-text="$t('projectPage.variableOptionsEmpty')"
                        :placeholder="
                          $t('projectPage.variableOptionsPlaceholder')
                        "
                        @update:model-value="
                          (val: string[]) => updateVariableList(variable, val)
                        "
                      >
                        <el-option
                          v-for="opt in parseVariableList(variable.value)"
                          :key="opt"
                          :label="opt"
                          :value="opt"
                        />
                      </el-select>
                      <el-input
                        v-else
                        v-model.trim="variable.value"
                        autocomplete="off"
                        :placeholder="
                          $t('projectPage.variableDefaultPlaceholder')
                        "
                      />

                      <el-tooltip
                        :content="$t('delete')"
                        placement="top"
                        :show-after="300"
                      >
                        <button
                          type="button"
                          class="custom-var-del-btn"
                          @click="handleCustomVariableDelete(index)"
                        >
                          <el-icon :size="15"><Delete /></el-icon>
                        </button>
                      </el-tooltip>
                    </div>
                    <div
                      v-if="isDuplicateVariableName(variable.name)"
                      class="custom-var-dup-tip"
                    >
                      {{ $t('projectPage.variableNameDuplicate') }}
                    </div>
                  </div>
                </div>
                <button
                  type="button"
                  class="custom-var-add-btn"
                  @click="handleCustomVariableAdd"
                >
                  <el-icon :size="14"><Plus /></el-icon>
                  <span>{{ $t('projectPage.addVariable') }}</span>
                </button>
              </template>
            </div>
          </el-tab-pane>
        </el-tabs>
      </el-form>
      <template #footer>
        <el-button
          :disabled="formProps.disabled"
          @click="dialogVisible = false"
        >
          {{ $t('cancel') }}
        </el-button>
        <el-button
          :disabled="formProps.disabled"
          :loading="formProps.disabled"
          type="primary"
          @click="submit"
        >
          {{ $t('confirm') }}
        </el-button>
      </template>
    </el-dialog>
    <el-dialog
      v-model="dialogAutoDeployVisible"
      :title="$t('setting')"
      :fullscreen="appStore.isMobile"
    >
      <el-form ref="autoDeployForm" :model="autoDeployFormData">
        <el-row style="margin: 10px">
          {{ $t('projectPage.autoDeployTitle') }}
        </el-row>
        <el-radio-group
          v-model="autoDeployFormData.autoDeploy"
          style="margin: 10px"
        >
          <el-radio :value="0">{{ $t('close') }}</el-radio>
          <el-radio :value="1">webhook</el-radio>
        </el-radio-group>
        <el-row
          v-show="autoDeployFormData.autoDeploy === 1"
          style="margin: 10px; white-space: pre-line"
        >
          <span v-if="selectedItem.repoType === 'svn'">
            {{
              $t('projectPage.autoDeploySVNTips', {
                projectId: autoDeployFormData.id,
                ref: `{\\"ref\\": \\"${selectedItem.branch}\\"}`,
              })
            }}
          </span>
          <span v-else>
            <el-row>
              <RepoURL
                style="font-size: 14px"
                :url="selectedItem.url"
                suffix="/-/settings/integrations"
                text="Gitlab Webhook"
              />、
              <RepoURL
                style="font-size: 14px"
                :url="selectedItem.url"
                suffix="/settings/hooks"
                text="Github Webhook"
              />、
              <RepoURL
                style="font-size: 14px"
                :url="selectedItem.url"
                suffix="/hooks"
                text="Gitee Webhook"
              />、
              <RepoURL
                style="font-size: 14px"
                :url="selectedItem.url"
                suffix="/settings/webhooks"
                text="Codeup Webhook"
              />
            </el-row>
            {{
              $t('projectPage.autoDeployGitTips', {
                projectId: autoDeployFormData.id,
              })
            }}
          </span>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="dialogAutoDeployVisible = false">
          {{ $t('cancel') }}
        </el-button>
        <el-button
          :disabled="autoDeployFormProps.disabled"
          type="primary"
          @click="setAutoDeploy"
        >
          {{ $t('confirm') }}
        </el-button>
      </template>
    </el-dialog>
    <el-dialog
      v-model="dialogFilesVisible"
      :title="$t('projectPage.repositoryDialogTitle')"
      :fullscreen="appStore.isMobile"
    >
      <explorer :project="selectedItem"></explorer>
    </el-dialog>
  </el-row>
</template>
<script lang="ts" setup>
import explorer from './components/Explorer.vue'
import pms from '@/permission'
import { scriptLang } from '@/const/const'
import Button from '@/components/Permission/Button.vue'
import {
  Search,
  Refresh,
  View,
  Link,
  Plus,
  Edit,
  QuestionFilled,
  Files,
  DocumentCopy,
  Delete,
} from '@element-plus/icons-vue'
import CodeEditor, {
  type EditorVariable,
} from '@/components/CodeEditor/index.vue'
import path from 'path-browserify'
import RepoURL from '@/components/RepoURL/index.vue'
import { isLink, hideURLPwd } from '@/utils'
import { NamespaceUserOption } from '@/api/namespace'
import { ServerOption } from '@/api/server'
import {
  ProjectList,
  ProjectPingRepos,
  ProjectRemoteBranchList,
  ProjectAdd,
  ProjectEdit,
  ProjectUserList,
  ProjectServerList,
  ProjectRemove,
  ProjectAutoDeploy,
  ProjectData,
  LabelList,
} from '@/api/project'
import type { ElRadioGroup, ElForm, ElInput, FormItemRule } from 'element-plus'
import { ref, computed, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/store/modules/app'

defineOptions({ name: 'ProjectIndex' })
const { t } = useI18n()
const appStore = useAppStore()

const searchProject = ref({
  projectName: '',
  label: [] as string[],
})
const dialogVisible = ref(false)
const dialogAutoDeployVisible = ref(false)
const dialogFilesVisible = ref(false)
const serverOption = ref<ServerOption['datagram']['list']>([])
const userOption = ref<NamespaceUserOption['datagram']['list']>([])
const selectedItem = ref({} as ProjectData)
const tableLoading = ref(false)
const tableData = ref<ProjectList['datagram']['list']>([])
const labelList = ref<LabelList['datagram']['list']>([])
const pagination = ref({ page: 1, rows: 20 })
const form = ref<InstanceType<typeof ElForm>>()
const formProps = ref({
  reviewURLParamOption: [
    {
      label: 'project_id',
      value: 'project_id=__PROJECT_ID__',
    },
    {
      label: 'project_name',
      value: 'project_name=__PROJECT_NAME__',
    },
    {
      label: 'branch',
      value: 'branch=__BRANCH__',
    },
    {
      label: 'environment',
      value: 'environment=__ENVIRONMENT__',
    },
    {
      label: 'commit_id',
      value: 'commit_id=__COMMIT_ID__',
    },
    {
      label: 'publish_time',
      value: 'publish_time=__PUBLISH_TIME__',
    },
    {
      label: 'publisher_id',
      value: 'publisher_id=__PUBLISHER_ID__',
    },
    {
      label: 'publisher_name',
      value: 'publisher_name=__PUBLISHER_NAME__',
    },
    {
      label: 'callback',
      value: 'callback=__CALLBACK__',
      disabled: true,
    },
  ],
  reviewURL: '',
  reviewURLParam: ['callback=__CALLBACK__'],
  symlink: false,
  disabled: false,
  label: [] as string[],
  branch: [] as string[],
  pinging: false,
  lsBranchLoading: false,
  tab: 'base',
})
const tempFormData = {
  id: 0,
  name: '',
  label: '',
  repoType: 'git',
  url: '',
  path: '',
  symlinkPath: '',
  symlinkBackupNumber: 10,
  script: {
    afterPull: { mode: '', content: '' },
    afterDeploy: { mode: '', content: '' },
    deployFinish: { mode: '', content: '' },
    customVariables: [] as { name: string; value: string; type: string }[],
  },
  environment: 1,
  branch: '',
  transferType: 'rsync',
  transferOption: '-rtv --exclude .git',
  deployServerMode: 'parallel',
  serverIds: [] as number[],
  userIds: [] as number[],
  review: 0,
  reviewURL: '',
  notifyType: 0,
  notifyTarget: '',
}
const formData = ref<typeof tempFormData>(
  JSON.parse(JSON.stringify(tempFormData))
)
const notifyTargetRules: FormItemRule[] = [
  {
    trigger: 'blur',
    validator: (_, value) => {
      if (value !== '' && formData.value.notifyType > 0) {
        return true
      } else if (formData.value.notifyType === 0) {
        return true
      } else {
        return new Error('Select the notice mode')
      }
    },
  },
]
const autoDeployForm = ref<InstanceType<typeof ElForm>>()
const autoDeployFormProps = ref({ disabled: false })
const autoDeployFormData = ref({ id: 0, autoDeploy: 0 })

getOptions()
getList()
getTagList()

const tablePage = computed(() => {
  let _tableData = tableData.value
  if (searchProject.value.projectName !== '') {
    _tableData = tableData.value.filter(
      (item) => item.name.indexOf(searchProject.value.projectName) !== -1
    )
  }
  if (searchProject.value.label.length > 0) {
    _tableData = _tableData.filter((item) =>
      item.label
        .split(',')
        .find((p) => searchProject.value.label.indexOf(p) !== -1)
    )
  }
  return {
    list: _tableData.slice(
      (pagination.value.page - 1) * pagination.value.rows,
      pagination.value.page * pagination.value.rows
    ),
    total: _tableData.length,
  }
})

function getOptions() {
  new ServerOption().request().then((response) => {
    serverOption.value = response.data.list
  })
  new NamespaceUserOption().request().then((response) => {
    userOption.value = response.data.list
  })
}

function getList() {
  tableLoading.value = true
  new ProjectList()
    .request()
    .then((response) => {
      tableData.value = response.data.list
    })
    .finally(() => {
      tableLoading.value = false
    })
}

function getTagList() {
  new LabelList().request().then((response) => {
    labelList.value = response.data.list
  })
}

function handleAdd() {
  if (formData.value.id > 0) {
    restoreFormData()
  }
  formProps.value.symlink = false
  dialogVisible.value = true
}

function handleShowFiles(data: ProjectData) {
  selectedItem.value = data
  dialogFilesVisible.value = true
}

function handleEdit(data: ProjectData) {
  formData.value = JSON.parse(JSON.stringify(data))
  formProps.value.symlink = formData.value.symlinkPath !== ''
  formProps.value.branch = []
  formProps.value.reviewURL = ''
  formProps.value.disabled = true
  formData.value.userIds = []
  formData.value.serverIds = []
  formProps.value.label = data.label != '' ? data.label.split(',') : []
  Promise.all([
    new ProjectUserList({ id: data.id }).request(),
    new ProjectServerList({ id: data.id }).request(),
  ]).then((values) => {
    const projectUserList = values[0].data.list
    const ProjectServerList = values[1].data.list
    formData.value.userIds = projectUserList.map((item) => item.userId)
    formData.value.serverIds = ProjectServerList.map((item) => item.serverId)
    formProps.value.disabled = false
  })

  if (formData.value.review === 1 && formData.value.reviewURL.length > 0) {
    formProps.value.reviewURLParam = []
    const url = new URL(formData.value.reviewURL)
    formProps.value.reviewURLParamOption.forEach((item) => {
      if (url.searchParams.has(item.value.split('=')[0])) {
        url.searchParams.delete(item.value.split('=')[0])
        formProps.value.reviewURLParam.push(item.value)
      }
    })
    formProps.value.reviewURL = url.href
  }
  dialogVisible.value = true
}

function handleCopy(data: ProjectData) {
  handleEdit(data)
  formData.value.id = 0
}

function handleRemove(data: ProjectData) {
  ElMessageBox.confirm(t('removeTips', { name: data.name }), t('tips'), {
    confirmButtonText: t('confirm'),
    cancelButtonText: t('cancel'),
    type: 'warning',
  })
    .then(() => {
      tableLoading.value = true
      new ProjectRemove({ id: data.id }).request().then(() => {
        ElMessage.success(t('success'))
        getList()
        getTagList()
      })
    })
    .catch(() => {
      ElMessage.info(t('cancel'))
    })
}

function getSymlinkPath(projectPath: string) {
  return path.normalize(
    path.dirname(projectPath) + '/goploy-symlink/' + path.basename(projectPath)
  )
}

const handleSymlink: InstanceType<typeof ElRadioGroup>['onChange'] = (
  value
) => {
  if (value) {
    formData.value.symlinkPath = getSymlinkPath(formData.value.path)
  } else {
    formData.value.symlinkPath = ''
  }
}

function handleAutoDeploy(data: ProjectData) {
  dialogAutoDeployVisible.value = true
  selectedItem.value = data
  autoDeployFormData.value.id = data.id
  autoDeployFormData.value.autoDeploy = data.autoDeploy
}

const customVarNameInputs = ref<Array<InstanceType<typeof ElInput> | null>>([])

function setCustomVarNameInputRef(index: number, el: unknown) {
  customVarNameInputs.value[index] = el as InstanceType<typeof ElInput> | null
}

function handleCustomVariableAdd() {
  if (!formData.value.script.customVariables) {
    formData.value.script.customVariables = []
  }
  formData.value.script.customVariables.push({
    name: '',
    value: '',
    type: 'string',
  })
  nextTick(() => {
    const lastIndex = formData.value.script.customVariables.length - 1
    customVarNameInputs.value[lastIndex]?.focus()
  })
}

function handleCustomVariableDelete(index: number) {
  formData.value.script.customVariables.splice(index, 1)
  customVarNameInputs.value.splice(index, 1)
}

function parseVariableList(value: string): string[] {
  if (!value) return []
  return value
    .split(/[,，]/)
    .map((item) => item.trim())
    .filter(Boolean)
}

function updateVariableList(
  variable: { name: string; value: string; type: string },
  values: string[]
) {
  const unique: string[] = []
  for (const raw of values) {
    for (const part of String(raw).split(/[,，]/)) {
      const trimmed = part.trim()
      if (trimmed && !unique.includes(trimmed)) {
        unique.push(trimmed)
      }
    }
  }
  variable.value = unique.join(',')
}

function isDuplicateVariableName(name: string): boolean {
  const trimmed = name.trim()
  if (!trimmed) return false
  return (
    (formData.value.script.customVariables || []).filter(
      (item) => item.name.trim() === trimmed
    ).length > 1
  )
}

enum ScriptKey {
  AfterPull = 'afterPull',
  AfterDeploy = 'afterDeploy',
  DeployFinish = 'deployFinish',
}

const commonScriptVariables = computed<EditorVariable[]>(() => [
  {
    name: '${PROJECT_ID}',
    value: formData.value.id > 0 ? String(formData.value.id) : 'project.id',
  },
  {
    name: '${PROJECT_NAME}',
    value: formData.value.name !== '' ? formData.value.name : 'project.name',
  },
  {
    name: '${PROJECT_PATH}',
    value: formData.value.path !== '' ? formData.value.path : 'project.path',
  },
  {
    name: '${PROJECT_SYMLINK_PATH}',
    value:
      formProps.value.symlink === true
        ? formData.value.symlinkPath
        : 'project.symlink_path',
  },
  {
    name: '${PROJECT_BRANCH}',
    value:
      formData.value.branch !== '' ? formData.value.branch : 'project.branch',
  },
  {
    name: '${PROJECT_ENV}',
    value:
      formData.value.environment > 0
        ? String(formData.value.environment)
        : 'project.environment',
  },
  {
    name: '${PROJECT_LABEL}',
    value: formData.value.label !== '' ? formData.value.label : 'project.label',
  },
  {
    name: '${REPOSITORY_TYPE}',
    value:
      formData.value.repoType !== ''
        ? formData.value.repoType
        : 'project.repoType',
  },
  { name: '${REPOSITORY_URL}', value: 'project.url' },
  { name: '${REPOSITORY_PATH}', value: 'project.repo_path' },
  { name: '${PUBLISH_TOKEN}', value: 'project.last_publish_token' },
])

const customScriptVariables = computed<EditorVariable[]>(() =>
  (formData.value.script?.customVariables || [])
    .filter((item) => item.name.trim() !== '')
    .map((item) => ({
      name: `\${${item.name.trim()}}`,
      value: item.value || item.type,
    }))
)

const afterPullVariables = computed<EditorVariable[]>(() => [
  ...commonScriptVariables.value,
  { name: '${PROJECT_SERVERS}', value: t('projectPage.jsonFormat') },
  { name: '${COMMIT_ID}', value: t('projectPage.commitID') },
  { name: '${COMMIT_SHORT_ID}', value: t('projectPage.commitIDShort') },
  { name: '${COMMIT_BRANCH}', value: t('projectPage.commitBranch') },
  { name: '${COMMIT_TAG}', value: t('projectPage.commitTag') },
  { name: '${COMMIT_AUTHOR}', value: t('projectPage.commitAuthor') },
  { name: '${COMMIT_TIMESTAMP}', value: t('projectPage.commitTimestamp') },
  ...customScriptVariables.value,
])

const afterDeployVariables = computed<EditorVariable[]>(() => [
  ...commonScriptVariables.value,
  {
    name: '${SERVER_TOTAL_NUMBER}',
    value:
      formData.value.serverIds.length > 0
        ? String(formData.value.serverIds.length)
        : 'server.total.number',
  },
  ...(formData.value.deployServerMode === 'serial'
    ? [{ name: '${SERVER_SERIAL_NUMBER}', value: 'start from 1' }]
    : []),
  { name: '${SERVER_ID}', value: 'server.id' },
  { name: '${SERVER_NAME}', value: 'server.name' },
  { name: '${SERVER_IP}', value: 'server.ip' },
  { name: '${SERVER_PORT}', value: 'server.port' },
  { name: '${SERVER_OWNER}', value: 'server.owner' },
  { name: '${SERVER_PASSWORD}', value: 'server.password' },
  { name: '${SERVER_PATH}', value: 'server.path' },
  { name: '${SERVER_JUMP_IP}', value: 'server.jump_ip' },
  { name: '${SERVER_JUMP_PORT}', value: 'server.jump_port' },
  { name: '${SERVER_JUMP_OWNER}', value: 'server.jump_owner' },
  { name: '${SERVER_JUMP_PASSWORD}', value: 'server.jump_password' },
  { name: '${SERVER_JUMP_PATH}', value: 'server.jump_path' },
  ...customScriptVariables.value,
])

function handleScriptModeChange(type: ScriptKey, mode: string) {
  const content = formData.value.script[type].content
  if (!content) return
  if (mode === 'cmd') {
    formData.value.script[type].content = content.replace(/\r?\n/g, '\r\n')
  } else {
    formData.value.script[type].content = content.replace(/\r\n/g, '\n')
  }
}

function submit() {
  form.value?.validate(async (valid) => {
    if (!valid) {
      return
    }
    formProps.value.disabled = true
    try {
      await new ProjectPingRepos({
        repoType: formData.value.repoType,
        url: formData.value.url,
      }).request()
    } catch {
      formProps.value.disabled = false
    }

    if (formData.value.review === 1 && formProps.value.reviewURL.length > 0) {
      const url = new URL(formProps.value.reviewURL)
      formProps.value.reviewURLParam.forEach((param) => {
        const [name, value] = param.split('=')
        url.searchParams.set(name, value)
      })
      formData.value.reviewURL = url.href
    } else {
      formData.value.reviewURL = ''
    }
    if (
      formProps.value.label.filter((p) => String(p).includes(',')).length > 0
    ) {
      ElMessage.error(t('projectPage.tagInvalid'))
      return
    }
    ;(formData.value.id === 0
      ? new ProjectAdd({
          ...formData.value,
          label: formProps.value.label.join(','),
        })
      : new ProjectEdit({
          ...formData.value,
          label: formProps.value.label.join(','),
        })
    )
      .request()
      .then(() => {
        dialogVisible.value = false
        ElMessage.success(t('success'))
        getList()
        getTagList()
      })
      .finally(() => {
        formProps.value.disabled = false
      })
  })
}

function setAutoDeploy() {
  autoDeployForm.value?.validate((valid) => {
    if (valid) {
      autoDeployFormProps.value.disabled = true
      new ProjectAutoDeploy(autoDeployFormData.value)
        .request()
        .then(() => {
          dialogAutoDeployVisible.value = false
          ElMessage.success(t('success'))
          getList()
        })
        .finally(() => {
          autoDeployFormProps.value.disabled = false
        })
      return Promise.resolve()
    } else {
      return Promise.reject()
    }
  })
}

function pingRepos() {
  if (formData.value.url === '' && formData.value.repoType !== 'empty') {
    ElMessage.error(t('projectPage.urlRequired'))
    formProps.value.branch = []
    return
  }
  formProps.value.pinging = true
  new ProjectPingRepos({
    repoType: formData.value.repoType,
    url: formData.value.url,
  })
    .request()
    .then(() => {
      ElMessage.success(t('success'))
    })
    .finally(() => {
      formProps.value.pinging = false
    })
}

function getRemoteBranchList() {
  if (formData.value.url === '' && formData.value.repoType !== 'empty') {
    ElMessage.error(t('projectPage.urlRequired'))
    formProps.value.branch = []
    return
  }

  if (formProps.value.branch.length > 0) {
    return
  }
  formProps.value.lsBranchLoading = true
  new ProjectRemoteBranchList({
    repoType: formData.value.repoType,
    url: formData.value.url,
  })
    .request()
    .then((response) => {
      formProps.value.branch = response.data.branch
      ElMessage.success(t('success'))
    })
    .finally(() => {
      formProps.value.lsBranchLoading = false
    })
}

function refresList() {
  searchProject.value = {
    projectName: '',
    label: [],
  }

  pagination.value.page = 1
  getList()
  getOptions()
}

function handlePageChange(page = 1) {
  pagination.value.page = page
}

function restoreFormData() {
  formData.value = JSON.parse(JSON.stringify(tempFormData))
}
</script>
<style lang="scss" scoped>
.tab-label-with-help {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.tab-help-icon {
  color: var(--el-text-color-placeholder);
  transition: color 0.15s ease;

  &:hover {
    color: var(--el-color-primary);
  }
}

.custom-var-editor {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.custom-var-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  padding: 36px 20px;
  border: 1px dashed var(--el-border-color);
  border-radius: var(--radius-lg);
  background: var(--el-fill-color-lighter);
  text-align: center;

  &-badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    height: 32px;
    padding: 0 12px;
    border-radius: var(--radius-md);
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-light);
    font-family: var(--font-mono);
    font-size: 13px;
    font-weight: 600;
    color: var(--el-color-primary);
  }

  &-desc {
    max-width: 420px;
    font-size: 13px;
    line-height: 1.5;
    color: var(--el-text-color-secondary);
  }
}

.custom-var-grid {
  display: grid;
  grid-template-columns: minmax(160px, 1fr) 112px minmax(190px, 1.35fr) 32px;
  gap: 10px;
  align-items: center;

  &.is-header {
    padding: 0 2px;
    font-size: 12px;
    font-weight: 500;
    color: var(--el-text-color-secondary);
  }
}

.custom-var-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.custom-var-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.custom-var-name-input {
  :deep(.el-input-group__prepend),
  :deep(.el-input-group__append) {
    padding: 0 8px;
    font-family: var(--font-mono);
    font-size: var(--font-size-xs);
    color: var(--el-text-color-secondary);
    background: var(--el-fill-color-lighter);
  }

  :deep(.el-input__inner) {
    font-family: var(--font-mono);
    font-size: 13px;
  }

  &.is-duplicate :deep(.el-input__wrapper) {
    box-shadow: 0 0 0 1px var(--el-color-danger) inset;
  }
}

.var-type-switch {
  display: grid;
  grid-template-columns: 1fr 1fr;
  height: 32px;
  padding: 2px;
  border-radius: var(--radius-md);
  background: var(--el-fill-color-light);
  border: 1px solid var(--el-border-color-lighter);

  &-btn {
    border: none;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--el-text-color-secondary);
    font-size: var(--font-size-xs);
    cursor: pointer;
    transition: background-color 0.15s ease, color 0.15s ease,
      box-shadow 0.15s ease;

    &:hover:not(.is-active) {
      color: var(--el-text-color-primary);
    }

    &.is-active {
      background: var(--el-bg-color);
      color: var(--el-color-primary);
      font-weight: 500;
      box-shadow: 0 1px 2px rgba(0, 0, 0, 0.08);
    }
  }
}

.custom-var-list-select {
  width: 100%;
}

.custom-var-del-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  padding: 0;
  border: none;
  border-radius: var(--radius-md);
  background: transparent;
  color: var(--el-text-color-secondary);
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease;

  &:hover {
    background: var(--el-color-danger-light-9);
    color: var(--el-color-danger);
  }
}

.custom-var-dup-tip {
  padding-left: 2px;
  font-size: var(--font-size-xs);
  color: var(--el-color-danger);
}

.custom-var-add-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  width: 100%;
  height: 34px;
  margin-top: 2px;
  border: 1px dashed var(--el-border-color);
  border-radius: var(--radius-md);
  background: transparent;
  color: var(--el-text-color-secondary);
  font-size: 13px;
  cursor: pointer;
  transition: border-color 0.15s ease, color 0.15s ease,
    background-color 0.15s ease;

  &:hover {
    border-color: var(--el-color-primary);
    color: var(--el-color-primary);
    background: var(--el-color-primary-light-9);
  }
}

@media (max-width: 640px) {
  .custom-var-grid.is-header {
    display: none;
  }

  .custom-var-grid.is-row {
    grid-template-columns: 1fr auto;
    gap: 8px;
    padding: 10px;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: var(--radius-lg);
    background: var(--el-fill-color-lighter);
  }

  .custom-var-list-select,
  .custom-var-grid.is-row > :nth-child(3) {
    grid-column: 1 / -1;
  }
}
</style>
