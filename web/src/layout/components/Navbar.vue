<template>
  <el-row class="navbar" align="middle">
    <el-dropdown
      class="navbar-namespace"
      trigger="click"
      placement="bottom"
      @command="handleNamespaceChange"
    >
      <div class="navbar-namespace-trigger">
        <img :src="logo" class="navbar-logo" />
        <span class="navbar-namespace-name">{{ namespace.name }}</span>
        <el-icon class="navbar-namespace-caret">
          <arrow-down />
        </el-icon>
      </div>
      <template #dropdown>
        <el-dropdown-menu v-loading="namespaceListLoading">
          <el-dropdown-item
            v-for="item in namespaceList"
            :key="item.namespaceId"
            :command="item"
          >
            {{ item.namespaceName }}
          </el-dropdown-item>
        </el-dropdown-menu>
      </template>
    </el-dropdown>
    <Sidebar class="sidebar-container" style="flex: 1; min-width: 0" />
    <div class="navbar-actions">
      <button
        type="button"
        class="navbar-action"
        :title="$t('navbar.darkMode')"
        :aria-label="$t('navbar.darkMode')"
        @click="toggleDark"
      >
        <el-icon>
          <Moon v-if="isDark" />
          <Sunny v-else />
        </el-icon>
      </button>
      <el-dropdown
        trigger="click"
        placement="bottom"
        @command="showTransformDialog"
      >
        <button
          type="button"
          class="navbar-action"
          :title="$t('navbar.toolbox')"
          :aria-label="$t('navbar.toolbox')"
        >
          <svg-icon icon-class="toolbox" />
        </button>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item command="time">{{
              $t('toolbox.dateTransform')
            }}</el-dropdown-item>
            <el-dropdown-item command="json">{{
              $t('toolbox.jsonPretty')
            }}</el-dropdown-item>
            <el-dropdown-item command="password">{{
              $t('toolbox.randomPWD')
            }}</el-dropdown-item>
            <el-dropdown-item command="unicode">{{
              $t('toolbox.unicodeConvert')
            }}</el-dropdown-item>
            <el-dropdown-item command="decodeURI">{{
              $t('toolbox.decodeURI')
            }}</el-dropdown-item>
            <el-dropdown-item command="md5">MD5 </el-dropdown-item>
            <el-dropdown-item command="cron">{{
              $t('toolbox.crontabTool')
            }}</el-dropdown-item>
            <el-dropdown-item command="qrcode">{{
              $t('toolbox.qrcode')
            }}</el-dropdown-item>
            <el-dropdown-item command="byte">{{
              $t('toolbox.byteTransform')
            }}</el-dropdown-item>
            <el-dropdown-item command="color">{{
              $t('toolbox.colorTransform')
            }}</el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
      <el-dropdown
        trigger="click"
        placement="bottom"
        @command="handleSetLanguage"
      >
        <button
          type="button"
          class="navbar-action"
          :title="$t('navbar.language')"
          :aria-label="$t('navbar.language')"
        >
          <svg-icon icon-class="global" />
        </button>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item
              :disabled="app.language === 'zh-cn'"
              command="zh-cn"
            >
              中文
            </el-dropdown-item>
            <el-dropdown-item :disabled="app.language === 'en'" command="en">
              English
            </el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
      <el-dropdown trigger="click">
        <button type="button" class="navbar-user">
          <span class="navbar-avatar">{{ userInitial }}</span>
          <span class="navbar-user-name">{{ user.name }}</span>
          <el-icon class="navbar-user-caret"><ArrowDown /></el-icon>
        </button>
        <template #dropdown>
          <el-dropdown-menu class="user-dropdown">
            <el-dropdown-item @click="profileVisible = true">
              {{ $t('navbar.profile') }}
            </el-dropdown-item>
            <el-link
              underline="never"
              href="https://docs.goploy.cn/"
              target="__blank"
            >
              <el-dropdown-item>
                {{ $t('navbar.doc') }}
              </el-dropdown-item>
            </el-link>
            <el-dropdown-item divided @click="logout">
              <span style="display: block; text-align: center">
                {{ $t('navbar.logout') }}
              </span>
            </el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </div>
    <el-dialog
      v-model="transformVisible"
      width="600px"
      append-to-body
      :close-on-click-modal="false"
      :fullscreen="app.isMobile"
    >
      <el-row class="transform-content">
        <TheDatetransform v-model="transformType" />
        <TheJSONPretty v-model="transformType" />
        <TheRandomPWD v-model="transformType" />
        <TheUnicode v-model="transformType" />
        <el-row v-show="transformType === 'decodeURI'" style="width: 100%">
          <el-input
            v-model="uri.escape"
            type="textarea"
            :autosize="{ minRows: 2 }"
            :placeholder="$t('toolbox.pleaseInputURI')"
          />
          <el-input
            :value="uri.escape ? decodeURI(uri.escape) : ''"
            style="margin-top: 10px"
            type="textarea"
            :autosize="{ minRows: 2 }"
            readonly
          />
        </el-row>
        <el-row v-show="transformType === 'md5'" style="width: 100%">
          <el-input
            v-model="md5.text"
            type="textarea"
            style="width: 100%"
            :autosize="{ minRows: 3 }"
          />
          <el-input
            :value="hashByMD5(md5.text)"
            style="width: 100%; margin-top: 10px"
            readonly
          />
        </el-row>

        <el-row v-show="transformType === 'qrcode'">
          <el-input
            v-model="qrcode.text"
            type="textarea"
            :autosize="{ minRows: 2 }"
          />
          <el-row style="margin-top: 10px" align="middle">
            <span style="width: 30px; font-size: 14px; margin-right: 10px">
              Size
            </span>
            <el-input-number v-model="qrcode.width" />
          </el-row>
          <VueQrcode
            style="text-align: center"
            :value="qrcode.text"
            :options="{ width: qrcode.width }"
          />
        </el-row>
        <TheCronstrue v-model="transformType" />
        <TheByteTransform v-model="transformType" />
        <TheRGBTransform v-model="transformType" />
      </el-row>
    </el-dialog>
    <ProfileDialog v-model="profileVisible" />
  </el-row>
</template>

<script lang="ts" setup>
import logo from '@/assets/images/logo.png'
import Sidebar from './Sidebar/index.vue'
import VueQrcode from '@chenfengyuan/vue-qrcode'
import { md5 as hashByMD5 } from '@/utils/md5'
import TheDatetransform from './Toolbox/TheDatetransform.vue'
import TheJSONPretty from './Toolbox/TheJSONPretty.vue'
import TheRandomPWD from './Toolbox/TheRandomPWD.vue'
import TheUnicode from './Toolbox/TheUnicode.vue'
import TheCronstrue from './Toolbox/TheCronstrue.vue'
import TheByteTransform from './Toolbox/TheByteTransform.vue'
import TheRGBTransform from './Toolbox/TheRGBTransform.vue'
import ProfileDialog from './ProfileDialog.vue'
import { ArrowDown } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/store/modules/app'
import { useUserStore } from '@/store/modules/user'
import { useTagsViewStore } from '@/store/modules/tagsView'
import { useRouter } from 'vue-router'
import { NamespaceUserData, NamespaceOption } from '@/api/namespace'
import { getNamespace, setNamespace, removeNamespace } from '@/utils/namespace'
import { computed, ref, reactive } from 'vue'
import { useDark } from '@vueuse/core'
import { Sunny, Moon } from '@element-plus/icons-vue'
const isDark = useDark()
function toggleDark() {
  isDark.value = !isDark.value
}
const transformVisible = ref(false)
const profileVisible = ref(false)
const transformType = ref('')
const qrcode = reactive({
  text: 'https://github.com/zhenorzz/goploy',
  width: 200,
})
const uri = reactive({
  escape: '',
})
const md5 = reactive({
  text: '',
})
const namespaceListLoading = ref(false)
const namespaceList = ref<NamespaceOption['datagram']['list']>()
const namespace = ref(getNamespace())
const { t, locale } = useI18n({ useScope: 'global' })
const router = useRouter()
const app = useAppStore()
const user = useUserStore()
const userInitial = computed(() =>
  (user.name || user.account || '?').trim().charAt(0).toUpperCase()
)
const tagsView = useTagsViewStore()

document.title = `Goploy-${namespace.value.name}`

function showTransformDialog(type: string) {
  transformVisible.value = true
  transformType.value = type
}

getNamespaceList()

function getNamespaceList() {
  namespaceListLoading.value = true
  new NamespaceOption()
    .request()
    .then((response) => {
      namespaceList.value = response.data.list
    })
    .finally(() => {
      namespaceListLoading.value = false
    })
}

function handleNamespaceChange(namespace: NamespaceUserData) {
  setNamespace({
    id: namespace.namespaceId,
    name: namespace.namespaceName,
    roleId: namespace.roleId,
  })
  ElLoading.service({ fullscreen: true })
  location.reload()
}

function handleSetLanguage(lang: string) {
  locale.value = lang
  app.setLanguage(lang)
  ElMessage.success(t('navbar.languageSwitched'))
}

async function logout() {
  await user.logout()
  await tagsView.delAllViews()
  removeNamespace()
  router.push(`/login`)
}
</script>

<style lang="scss" scoped>
.navbar {
  width: 100vw;
  height: 56px;
  flex-wrap: nowrap;
  overflow: hidden;
  position: relative;
  z-index: 10;
  background-color: var(--el-bg-color);
  border-bottom: 1px solid var(--el-border-color-light);
  box-shadow: 0 1px 3px rgba(15, 23, 42, 0.04);
  &-namespace {
    display: inline-flex;
    align-items: center;
    height: 100%;
    padding: 0 14px;
    cursor: pointer;
    flex-shrink: 0;
    transition: background-color 0.15s, color 0.15s;
    :deep(.el-tooltip__trigger) {
      display: inline-flex;
      align-items: center;
      height: 100%;
      outline: none;
    }
    &:hover {
      color: var(--el-menu-hover-text-color);
      background-color: var(--el-menu-hover-bg-color);
    }
  }
  &-namespace-trigger {
    display: inline-flex;
    align-items: center;
    height: 100%;
  }
  &-namespace-name {
    line-height: 1;
    font-size: var(--font-size-base);
    font-weight: 500;
  }
  &-namespace-caret {
    margin-left: 6px;
    font-size: var(--font-size-xs);
  }
  // box-shadow: 0 1px 4px rgba(0, 21, 41, 0.08);
  &-logo {
    display: block;
    width: 28px;
    height: 28px;
    object-fit: contain;
    margin-right: 8px;
  }

  .navbar-actions {
    display: flex;
    align-items: center;
    gap: 4px;
    margin-left: 8px;
    padding-right: 12px;
  }
  .navbar-action {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    padding: 0;
    font-size: 17px;
    color: var(--el-text-color-regular);
    cursor: pointer;
    background: transparent;
    border: none;
    border-radius: var(--radius-md);
    transition: background-color 0.15s, color 0.15s;
    &:hover {
      color: var(--el-text-color-primary);
      background-color: var(--el-fill-color-light);
    }
  }
  .navbar-user {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    height: 32px;
    padding: 0 8px 0 4px;
    margin-left: 4px;
    color: var(--el-text-color-regular);
    cursor: pointer;
    background: transparent;
    border: none;
    border-radius: var(--radius-pill);
    transition: background-color 0.15s;
    &:hover {
      background-color: var(--el-fill-color-light);
    }
  }
  .navbar-avatar {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 26px;
    height: 26px;
    font-size: var(--font-size-xs);
    font-weight: 600;
    color: var(--el-color-primary);
    background-color: var(--el-color-primary-light-9);
    border-radius: 50%;
  }
  .navbar-user-name {
    max-width: 120px;
    overflow: hidden;
    font-size: var(--font-size-base);
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .navbar-user-caret {
    font-size: var(--font-size-xs);
    color: var(--el-text-color-secondary);
  }
}
</style>
