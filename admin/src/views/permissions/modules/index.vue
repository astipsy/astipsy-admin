<template>
  <div>
    <div class="table-default">
      <Operate :show="open" />
      <el-table :data="tableData" class="mt-3" v-loading="loading">
        <el-table-column prop="name" label="名称" />
        <el-table-column prop="identifier" label="标识" />
        <el-table-column prop="description" label="简介" />
        <el-table-column label="操作" width="200">
          <template #default="scope">
            <Update v-if="scope.row.identifier != 'permissions'" @click="open(scope.row.id)" />
            <Destroy v-if="scope.row.identifier != 'permissions'" @click="destroy(api, scope.row.id)" />
          </template>
        </el-table-column>
      </el-table>
    </div>

    <Dialog v-model="visible" :title="title" destroy-on-close>
      <Create @close="close(reset)" :primary="id" :api="api" />
    </Dialog>
  </div>
</template>

<script lang="ts" setup>
// @ts-nocheck
import { computed, onMounted } from 'vue'
import Create from './form/create.vue'
import { useGetList } from '@/composables/curd/useGetList'
import { useDestroy } from '@/composables/curd/useDestroy'
import { useOpen } from '@/composables/curd/useOpen'

const api = 'permissions/modules'

const { data, query, search, reset, loading } = useGetList(api)
const { destroy, deleted } = useDestroy()

const tableData = computed(() => data.value)
const { open, close, title, visible, id } = useOpen()

onMounted(() => {
  search()

  deleted(reset)
})
</script>
