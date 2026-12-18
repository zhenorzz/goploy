<template>
  <el-dialog
    :model-value="modelValue"
    :title="$t('navbar.profile')"
    :fullscreen="appStore.isMobile"
    width="520px"
    append-to-body
    @update:model-value="handleVisibleChange"
  >
    <section class="profile-section">
      <h4 class="profile-section-title">{{ $t('userPage.changePassword') }}</h4>
      <el-form
        ref="form"
        :rules="formRules"
        :model="formData"
        label-position="top"
      >
        <el-form-item :label="$t('userPage.oldPassword')" prop="old">
          <el-input v-model="formData.old" type="password" show-password />
        </el-form-item>
        <el-form-item :label="$t('userPage.newPassword')" prop="new">
          <el-input
            v-model="formData.new"
            type="password"
            show-password
            autocomplete="off"
          />
        </el-form-item>
        <el-form-item :label="$t('userPage.rePassword')" prop="confirm">
          <el-input
            v-model="formData.confirm"
            type="password"
            show-password
            autocomplete="off"
          />
        </el-form-item>
        <el-form-item>
          <el-button
            :loading="formProps.loading"
            type="primary"
            @click="changePassword()"
          >
            {{ $t('save') }}
          </el-button>
        </el-form-item>
      </el-form>
    </section>
    <section class="profile-section">
      <h4 class="profile-section-title">
        {{ $t('userPage.apiKey') }}
        <el-link
          underline="never"
          href="//api-docs.goploy.cn"
          target="_blank"
          :icon="QuestionFilled"
          class="profile-section-help"
        />
      </h4>
      <div class="api-key-row">
        <code class="api-key-value">{{
          apiKey
            ? showApiKey
              ? apiKey
              : '****************'
            : $t('userPage.apiKeyEmpty')
        }}</code>
        <el-tooltip :content="$t('copy')" placement="top">
          <el-button
            link
            :icon="CopyDocument"
            :aria-label="$t('copy')"
            @click="copyApiKey()"
          />
        </el-tooltip>
        <el-tooltip :content="$t('view')" placement="top">
          <el-button
            link
            :icon="View"
            :aria-label="$t('view')"
            @click="showApiKey = !showApiKey"
          />
        </el-tooltip>
        <el-tooltip :content="$t('userPage.regenerate')" placement="top">
          <el-button
            link
            :icon="RefreshRight"
            :aria-label="$t('userPage.regenerate')"
            @click="generateApiKey()"
          />
        </el-tooltip>
      </div>
    </section>
  </el-dialog>
</template>

<script lang="ts" setup>
import {
  QuestionFilled,
  CopyDocument,
  View,
  RefreshRight,
} from '@element-plus/icons-vue'
import type { ElForm } from 'element-plus'
import { validPassword } from '@/utils/validate'
import {
  UserChangePassword,
  UserGetApiKey,
  UserGenerateApiKey,
} from '@/api/user'
import { ref, watch } from 'vue'
import { copy } from '@/utils'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/store/modules/app'

defineOptions({ name: 'ProfileDialog' })
const props = defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [value: boolean] }>()
const { t } = useI18n()
const appStore = useAppStore()
const apiKey = ref('')
const showApiKey = ref(false)
const form = ref<InstanceType<typeof ElForm>>()
const formData = ref({
  old: '',
  new: '',
  confirm: '',
})
const formProps = ref({ loading: false })

const formRules: InstanceType<typeof ElForm>['rules'] = {
  old: [
    {
      required: true,
      message: t('requiredTips', { field: t('userPage.oldPassword') }),
      trigger: ['blur'],
    },
  ],
  new: [
    {
      required: true,
      trigger: ['blur'],
      validator: (_, value) => {
        if (!validPassword(value)) {
          return new Error(t('userPage.passwordRuleTips'))
        } else {
          return true
        }
      },
    },
  ],
  confirm: [
    {
      required: true,
      validator: (_, value) => {
        if (value === '') {
          return new Error(t('userPage.passwordAgain'))
        } else if (value !== formData.value.new) {
          return new Error(t('userPage.passwordNotMatch'))
        } else {
          return true
        }
      },
      trigger: ['blur'],
    },
  ],
}

watch(
  () => props.modelValue,
  (visible) => {
    if (!visible) return
    formData.value = { old: '', new: '', confirm: '' }
    form.value?.clearValidate()
    showApiKey.value = false
    getApiKey()
  }
)

function handleVisibleChange(value: boolean) {
  emit('update:modelValue', value)
}

function changePassword() {
  form.value?.validate((valid) => {
    if (valid) {
      formProps.value.loading = true
      new UserChangePassword({
        oldPwd: formData.value.old,
        newPwd: formData.value.new,
      })
        .request()
        .then(() => {
          formProps.value.loading = false
          ElMessage.success(t('success'))
        })
        .catch(() => {
          formProps.value.loading = false
        })
      return Promise.resolve()
    } else {
      return Promise.reject()
    }
  })
}

function getApiKey() {
  new UserGetApiKey().request().then((response) => {
    apiKey.value = response.data
    if (apiKey.value == '') {
      showApiKey.value = true
    }
  })
}

function copyApiKey() {
  copy(apiKey.value)
}

function generateApiKey() {
  ElMessageBox.confirm(t('userPage.generateApiKeyTips'), t('tips'), {
    confirmButtonText: t('confirm'),
    cancelButtonText: t('cancel'),
    type: 'warning',
  })
    .then(() => {
      new UserGenerateApiKey().request().then((response) => {
        apiKey.value = response.data
        showApiKey.value = true
        ElMessage.success(t('success'))
      })
    })
    .catch(() => {
      ElMessage.info(t('cancel'))
    })
}
</script>

<style lang="scss" scoped>
.profile-section + .profile-section {
  margin-top: 20px;
  padding-top: 20px;
  border-top: 1px solid var(--el-border-color-lighter);
}

.profile-section-title {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0 0 16px;
  font-size: var(--font-size-base);
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.profile-section-help {
  color: var(--el-text-color-secondary);
}

.api-key-row {
  display: flex;
  align-items: center;
  gap: 4px;
}

.api-key-value {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  padding: 6px 10px;
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
  color: var(--el-text-color-regular);
  white-space: nowrap;
  text-overflow: ellipsis;
  background-color: var(--el-fill-color-light);
  border-radius: var(--radius-sm);
}
</style>
