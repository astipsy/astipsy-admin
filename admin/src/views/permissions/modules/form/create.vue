<template>
  <el-form :model="formData" label-width="120px" ref="form" v-loading="loading" class="pr-4">
    <el-form-item label="名称" prop="name" :rules="[{ required: true, message: '名称必须填写' }]">
      <el-input v-model="formData.name" name="name" clearable />
    </el-form-item>
    <el-form-item label="标识" prop="identifier" :rules="[{ required: true, message: '名称必须填写' }]">
      <el-input v-model="formData.identifier" name="identifier" clearable :disabled="identifierDisabled" />
    </el-form-item>
    <el-form-item label="简介" prop="description">
      <el-input v-model="formData.description" name="description" clearable type="textarea" />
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

import { ref, onMounted } from 'vue'

const props = defineProps({
  primary: [Number, String],
  api: String
})

const identifierDisabled = ref(false)

const { formData, form, loading, submitForm, close } = useCreate(props.api, props.primary)

if (props.primary) {
  useShow(props.api, props.primary, formData)
  identifierDisabled.value = true
}
const emit = defineEmits(['close'])

onMounted(() => {
  close(() => emit('close'))
})
</script>
