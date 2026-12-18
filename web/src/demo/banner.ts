export function mountDemoBadge(): void {
  if (document.getElementById('goploy-demo-badge')) return

  const style = document.createElement('style')
  style.textContent = `
    #goploy-demo-badge {
      position: fixed;
      right: 16px;
      bottom: 16px;
      z-index: 2500;
      display: inline-flex;
      align-items: center;
      gap: 8px;
      padding: 6px 12px;
      border-radius: 999px;
      font-size: 12px;
      line-height: 1.4;
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
      background: var(--el-bg-color-overlay, #ffffff);
      color: var(--el-text-color-primary, #303133);
      border: 1px solid var(--el-border-color, #dcdfe6);
      box-shadow: 0 4px 16px rgba(15, 23, 42, 0.12);
    }
    #goploy-demo-badge .demo-dot {
      width: 7px;
      height: 7px;
      border-radius: 50%;
      background: #22c55e;
      box-shadow: 0 0 0 3px rgba(34, 197, 94, 0.2);
      flex-shrink: 0;
    }
    #goploy-demo-badge .demo-sep {
      color: var(--el-border-color-darker, #cdd0d6);
    }
    #goploy-demo-badge a {
      color: var(--el-color-primary, #409eff);
      text-decoration: none;
      font-weight: 500;
    }
    #goploy-demo-badge a:hover {
      text-decoration: underline;
    }
    #goploy-demo-badge button {
      border: none;
      background: transparent;
      color: var(--el-text-color-secondary, #909399);
      cursor: pointer;
      padding: 0 2px;
      font-size: 14px;
      line-height: 1;
    }
    #goploy-demo-badge button:hover {
      color: var(--el-text-color-primary, #303133);
    }
  `
  document.head.appendChild(style)

  const badge = document.createElement('div')
  badge.id = 'goploy-demo-badge'
  badge.innerHTML = `
    <span class="demo-dot"></span>
    <span>Live Demo · Mock Data</span>
    <span class="demo-sep">|</span>
    <a href="https://github.com/zhenorzz/goploy" target="_blank" rel="noopener">GitHub</a>
    <span class="demo-sep">|</span>
    <a href="https://goploy.cn" target="_blank" rel="noopener">goploy.cn</a>
    <button type="button" title="Hide" aria-label="Hide">&times;</button>
  `
  const closeBtn = badge.querySelector('button')
  closeBtn?.addEventListener('click', () => badge.remove())
  document.body.appendChild(badge)
}
