<template>
    <div class="w-[700px] p-[20px]">
        <ElForm ref="formRef" :model="formData" :rules="rules" label-width="120px">
            <ElFormItem label="联系平台" prop="platform">
                <ElInput v-model="formData.platform" placeholder="请输入联系平台" />
                <ElText size="small">第三方语音联系平台（KOOK）</ElText>
            </ElFormItem>
            <ElFormItem label="平台号码" prop="number">
                <ElInput v-model="formData.number" placeholder="请输入平台号码" />
                <ElText size="small">第三方语音联系平台频道号码</ElText>
            </ElFormItem>
            <ElFormItem label="联系平台图标" prop="icon">
                <ArtUpload  class="w-full"
                    :class="formData.icon != '' ? 'mb-[-11px]' : ''"
                    @success="handleIcon"
                    >
                    <ElAvatar v-if="formData.icon != ''"
                    shape="square"
                        :size="80" :src="formData.icon" />
                    <ElButton v-if="formData.icon == ''" type="primary">选择文件</ElButton>
                </ArtUpload>
                <ElText size="small">联系平台图标,尺寸建议20*20</ElText>
            </ElFormItem>
            <ElFormItem label="客服二维码" prop="wechat">
                <ArtUpload  class="w-full"
                    :class="formData.wechat != '' ? 'mb-[-11px]' : ''"
                    @success="handleWechat"
                    >
                    <ElAvatar v-if="formData.wechat != ''"
                    shape="square"
                        :size="80" :src="formData.wechat" />
                    <ElButton v-if="formData.wechat == ''" type="primary">选择文件</ElButton>
                </ArtUpload>
                <ElText size="small">客服微信二维码,尺寸建议20*20</ElText>
            </ElFormItem>
            <ElFormItem>
                <ElButton @click="handleSubmit" type="primary">更新保存</ElButton>
            </ElFormItem>
        </ElForm>
    </div>
</template>

<script setup lang="ts">
import { fetchGetSystemContact, fetchPostSystemContact } from '@/api/system';
import { FormInstance, FormRules } from 'element-plus';


// 表单实例
const formRef = ref<FormInstance>()
// 表单数据
const formData = reactive<System.Params.Contact>({
    platform: "",
    number: "",
    icon: "",
    wechat: "",
})
// 表单验证规则
const rules: FormRules = {
    platform: [
        { required: true, message: '请输入联系平台', trigger: 'blur' }
    ],
    number: [
        { required: true, message: '请输入平台平台号码', trigger: 'blur' }
    ],
    icon: [
        { required: true, message: '请上传平台图标', trigger: 'blur' }
    ],
    wechat: [
        { required: true, message: '请上传客服微信', trigger: 'blur' }
    ],
}
const handleWechat = (e:string)=>{
    formData.wechat = e
}

const handleIcon = (e:string)=>{
    formData.icon = e
}


const handleSubmit = async () => {
    if (!formRef.value) return

    try {
        await formRef.value.validate()
        await fetchPostSystemContact(formData)
        // getData()
        ElMessage.success('更新成功')
    } catch (error) {
        console.log('表单验证失败:', error)
    }
  }

const getData = async () =>{
  const res = await fetchGetSystemContact()
  Object.assign(formData,res)
}

onMounted(()=>{
    getData()
})
</script>