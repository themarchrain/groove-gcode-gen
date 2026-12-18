<script setup lang="ts">
import { NIcon } from 'naive-ui'
import { WarningOutline } from '@vicons/ionicons5'
</script>

<template>
  <footer class="safety-banner" role="note" aria-label="安全操作声明">
    <NIcon class="safety-icon" size="16" aria-hidden="true">
      <WarningOutline />
    </NIcon>
    <span class="safety-text">
      <strong>安全操作声明：</strong>数控车床加工涉及人身与设备安全，所有自动生成的 G 代码在首次正式切削前，务必先经过数控仿真软件验证，或在机床上抬高刀偏、空运行核对轨迹无误后再装夹试切。
    </span>
  </footer>
</template>

<style scoped>
.safety-banner {
  display: flex;
  flex: 0 0 34px;
  align-items: center;
  gap: 8px;
  height: 34px;
  padding: 0 14px;
  overflow: hidden;
  color: #92400e;
  background: #fffbeb;
  border-top: 1px solid #fde68a;
  font-size: 12px;
  line-height: 1.2;
}

.safety-icon {
  flex: 0 0 auto;
  color: var(--color-warning);
}

.safety-text {
  min-width: 0;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.safety-text strong {
  color: #78350f;
  font-weight: 700;
}
</style>
