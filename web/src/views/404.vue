<template>
  <div class="not-found">
    <div class="not-found-body">
      <span class="not-found-oops">{{ $t('notFoundPage.oops') }}</span>
      <div class="not-found-code">404</div>
      <h2 class="not-found-title">{{ $t('notFoundPage.pageNotFound') }}</h2>
      <p class="not-found-desc">{{ $t('notFoundPage.pageNotFoundTips') }}</p>
      <el-button type="primary" @click="goHome">
        {{ $t('notFoundPage.backToHome') }}
      </el-button>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { useRouter } from 'vue-router'

defineOptions({ name: 'Page404' })
const router = useRouter()

function goHome() {
  router.push('/')
}
</script>

<style lang="scss" scoped>
.not-found {
  display: flex;
  align-items: center;
  justify-content: center;
  height: calc(100vh - 122px);
  padding: 24px;
}

.not-found-body {
  display: flex;
  flex-direction: column;
  align-items: center;
  max-width: 420px;
  text-align: center;
}

.not-found-oops {
  font-size: var(--font-size-xs);
  font-weight: 600;
  color: var(--el-color-primary);
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.not-found-code {
  margin: 8px 0 4px;
  font-family: var(--font-mono);
  font-size: 96px;
  font-weight: 700;
  line-height: 1;
  color: var(--el-text-color-placeholder);
}

.not-found-title {
  margin: 0 0 8px;
  font-size: 18px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.not-found-desc {
  margin: 0 0 24px;
  font-size: var(--font-size-base);
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}
</style>
