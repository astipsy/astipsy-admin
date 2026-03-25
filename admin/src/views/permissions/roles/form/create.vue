<template>
  <el-form :model="formData" label-width="120px" ref="form" v-loading="loading" class="pr-6">
    <el-form-item label="上级角色" prop="parent_id" v-if="!primary">
      <el-cascader
        :options="roles"
        name="parent_id"
        v-model="formData.parent_id"
        clearable
        check-strictly
        class="w-full"
        @change="getPermissions"
        :props="{ value: 'id', label: 'role_name', checkStrictly: true }"
      />
    </el-form-item>
    <el-form-item
      label="角色名称"
      prop="role_name"
      :rules="[
        {
          required: true,
          message: '角色名称必须填写'
        }
      ]"
    >
      <el-input v-model="formData.role_name" name="role_name" clearable />
    </el-form-item>
    <el-form-item
      label="角色标识"
      prop="identify"
      :rules="[
        {
          required: true,
          message: '角色标识必须填写'
        }
      ]"
    >
      <el-input v-model="formData.identify" name="identify" clearable />
    </el-form-item>

    <el-form-item label="角色描述" prop="description">
      <el-input v-model="formData.description" name="description" clearable type="textarea" />
    </el-form-item>
    <el-form-item
      label="自定义权限"
      prop="departments"
      v-if="showDepartments"
      :rules="[
        {
          required: true,
          message: '自定义权限必须选择'
        }
      ]"
    >
      <el-tree-select
        v-model="formData.departments"
        value-key="id"
        class="w-full"
        :data="departments"
        :render-after-expand="false"
        show-checkbox
        multiple
        :props="{ value: 'id', label: 'department_name' }"
      />
    </el-form-item>
    <el-form-item label="角色权限" prop="permissions">
      <div class="w-full h-40 pt-2 pl-2 overflow-auto border border-gray-300 rounded">
        <el-tree
          ref="permissionTree"
          v-model="formData.permissions"
          :data="permissions"
          node-key="id"
          class="w-full"
          :props="{ label: 'permission_name', value: 'id' }"
          show-checkbox
          :default-expand-all="false"
          @check="selectPermissions"
          :empty-text="permissionLoadingText"
        />
      </div>
    </el-form-item>
    <div class="flex justify-end">
      <el-button type="primary" @click="submitForm(form)">{{ $t('system.confirm') }}</el-button>
    </div>
  </el-form>
</template>

<script lang="ts" setup>
// @ts-nocheck
import { useCreate } from '@/composables/curd/useCreate'
import { useShow } from '@/composables/curd/useShow'
import { nextTick, onMounted, ref, unref, watch } from 'vue'
import http from '@/support/http'

const props = defineProps({
  primary: [String, Number],
  api: String,
  hasPermissions: { type: Array, default: () => [] }
})

const emit = defineEmits(['close'])

const { formData, form, loading, submitForm, close, beforeCreate, beforeUpdate } = useCreate(props.api as string, props.primary)

if (props.primary) {
  const { afterShow } = useShow(props.api as string, props.primary, formData)
  // 更新角色值
  afterShow.value = (formData: any) => {
    const data = unref(formData)
    data.parent_id = data.parent_id ? [data.parent_id] : 0

    if (!data.data_range) {
      data.data_range = null
    }

    formData.value = data
    // 这里需要获取角色的上级的权限以限制可用权限范围
    getPermissions(data.parent_id)
  }
}

const roles = ref<any[]>([])
const permissions = ref<any[]>([])
// 权限树对象
const permissionTree = ref()
//  部门
const departments = ref<any[]>([])
const showDepartments = ref<boolean>(false)

const permissionLoadingText = ref<string>('加载中...')

const filterPermissionTree = (nodes: any[], allowed: Set<number>) => {
  if (!Array.isArray(nodes) || nodes.length === 0) {
    return []
  }

  const out: any[] = []
  for (const node of nodes) {
    const nodeId = Number(node?.id || 0)
    const children = filterPermissionTree(Array.isArray(node?.children) ? node.children : [], allowed)
    const actions = Array.isArray(node?.actions)
      ? node.actions.filter((a: any) => allowed.has(Number(a?.id || 0)))
      : []

    const keep = allowed.has(nodeId) || children.length > 0 || actions.length > 0
    if (!keep) {
      continue
    }

    out.push({
      ...node,
      children,
      actions
    })
  }
  return out
}

const normalizePermissionIDs = (raw: any) => {
  if (!Array.isArray(raw)) {
    return []
  }
  if (raw.length === 0) {
    return []
  }
  if (typeof raw[0] === 'number') {
    return raw.map((v: any) => Number(v)).filter((v: number) => v > 0)
  }
  return raw.map((v: any) => Number(v?.id || 0)).filter((v: number) => v > 0)
}

// 获取权限（选择上级角色后，权限树要限制在上级角色的权限范围内）
const getPermissions = async (value: any = 0) => {
  const parentRoleId = getParent(value)
  if (parentRoleId > 0) {
    const [roleResp, permResp] = await Promise.all([
      http.get('permissions/roles/' + parentRoleId),
      http.get('permissions/permissions', { from: 'role' })
    ])

    const allowedIDs = new Set<number>(normalizePermissionIDs(roleResp?.data?.data?.permissions))
    const fullTree = Array.isArray(permResp?.data?.data?.list) ? permResp.data.data.list : []
    permissions.value = filterPermissionTree(fullTree, allowedIDs)

    if (Array.isArray(formData.value?.permissions) && allowedIDs.size > 0) {
      formData.value.permissions = formData.value.permissions.filter((id: any) => allowedIDs.has(Number(id)))
    }

    setCheckedPermissions()
    return
  }

  const r = await http.get('permissions/permissions', { from: 'role' })
  permissions.value = r.data.data.list
  setCheckedPermissions()
}

// 设置已选权限
const setCheckedPermissions = () => {
  nextTick(() => {
    const tree = permissionTree.value
    if (!tree || typeof tree.setChecked !== 'function') {
      return
    }
    if (!Array.isArray(props.hasPermissions) || props.hasPermissions.length === 0) {
      return
    }
    props.hasPermissions.forEach(p => {
      tree.setChecked(p.id, true, false)
    })
  })

  if (!Array.isArray(permissions.value) || permissions.value.length === 0) {
    permissionLoadingText.value = '暂无数据'
  }
}

// 获取角色信息
const getRoles = () => {
  http.get(props.api, { id: props.primary ? props.primary : '' }).then(r => {
    roles.value = r.data.data.list
  })
}

const getDepartments = () => {
  http.get('permissions/departments').then(r => {
    departments.value = r.data.data.list
  })
}

// 新增默认获取全部权限
if (!props.primary) {
  getPermissions()
}

// 页面挂载完成后
onMounted(() => {
  getRoles()
  getDepartments()
  close(() => emit('close'))
  watch(
    formData,
    function (value) {
      // 如果数据权限是自定义数据
      showDepartments.value = value.data_range === 2
    },
    { deep: true }
  )
})

const selectPermissions = (checkedNodes, checkedKeys) => {
  formData.value.permissions = checkedKeys.checkedKeys.concat(checkedKeys.halfCheckedKeys).sort()
}

// 创建前的钩子
beforeCreate.value = () => {
  formData.value.parent_id = getParent(formData.value.parent_id)
}

// 更新前的钩子
beforeUpdate.value = () => {
  const permissionIds = []
  formData.value.permissions.forEach(item => {
    permissionIds.push(item)
  })

  formData.value.permissions = permissionIds
  formData.value.parent_id = getParent(formData.value.parent_id)
}

function getParent(parentId: any) {
  if (Array.isArray(parentId)) {
    return parentId.length > 0 ? Number(parentId[parentId.length - 1]) : 0
  }
  if (typeof parentId === 'number') {
    return parentId
  }
  if (typeof parentId === 'string') {
    const v = Number(parentId)
    return Number.isFinite(v) ? v : 0
  }
  return 0
}
</script>
<style scoped>
:deep(.el-tree .el-tree__empty-block .el-tree__empty-text) {
  @apply left-10 top-4;
}
:deep(.el-tree-node .is-expanded .el-tree-node__children) {
  @apply flex flex-wrap pl-9;
}
:deep(.el-tree-node .is-expanded .el-tree-node__children .el-tree-node__content) {
  padding-left: 0 !important;
}
</style>
