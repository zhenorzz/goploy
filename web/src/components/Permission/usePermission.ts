import { computed } from 'vue'
import { usePermissionStore } from '@/store/modules/permission'

export function usePermission(props: { permissions?: number[] }) {
  const store = usePermissionStore()
  return computed(() =>
    props.permissions?.some((id) => store.permissionIds.includes(id))
  )
}
